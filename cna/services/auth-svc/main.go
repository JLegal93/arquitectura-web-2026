package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtSecret = []byte("fpuna-arqweb-2026")

type Client struct {
	ID           string
	PasswordHash string
	Scope        string
}

type TokenRequest struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

type RevokeRequest struct {
	JTI string `json:"jti"`
}

type Claims struct {
	Scope string `json:"scope"`
	jwt.RegisteredClaims
}

var clients = map[string]Client{}
var revokedTokens = map[string]bool{}

func init() {
	addClient("search-reader", "search-secret", "search:read")
	addClient("auditor", "audit-secret", "audit:read")
	addClient("exporter", "export-secret", "export:read export:write")
}

func addClient(id, secret, scope string) {
	hash, _ := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)

	clients[id] = Client{
		ID:           id,
		PasswordHash: string(hash),
		Scope:        scope,
	}
}

func healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"alive"}`))
}

func readyz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ready"}`))
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	w.Write([]byte(
		"auth_requests_total{result=\"success\"} 1\n" +
		"auth_tokens_issued_total 1\n",
	))
}
func tokenHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req TokenRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	client, ok := clients[req.ClientID]

	if !ok {
		http.Error(w, "invalid client", http.StatusUnauthorized)
		return
	}

	if bcrypt.CompareHashAndPassword(
		[]byte(client.PasswordHash),
		[]byte(req.ClientSecret),
	) != nil {
		http.Error(w, "invalid client", http.StatusUnauthorized)
		return
	}

	now := time.Now()

	claims := Claims{
		Scope: client.Scope,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   client.ID,
			ID:        req.ClientID + "-" + now.Format("20060102150405"),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(jwtSecret)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]any{
		"access_token": tokenString,
		"token_type":   "Bearer",
		"expires_in":   900,
	})
}

func revokeHandler(w http.ResponseWriter, r *http.Request) {

	var req RevokeRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	revokedTokens[req.JTI] = true

	json.NewEncoder(w).Encode(map[string]string{
		"status": "revoked",
		"jti":    req.JTI,
	})
}

func validateHandler(w http.ResponseWriter, r *http.Request) {

	tokenString := strings.TrimPrefix(
		r.Header.Get("Authorization"),
		"Bearer ",
	)

	scopeRequired := r.Header.Get("X-Required-Scope")

	claims := &Claims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		},
	)

	if err != nil || !token.Valid {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	if revokedTokens[claims.ID] {
		http.Error(w, "revoked token", http.StatusUnauthorized)
		return
	}

	if scopeRequired != "" &&
		!strings.Contains(claims.Scope, scopeRequired) {

		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8084"
	}

	http.HandleFunc("/healthz", healthz)
	http.HandleFunc("/readyz", readyz)
	http.HandleFunc("/metrics", metricsHandler)

	http.HandleFunc("/v2/auth/token", tokenHandler)
	http.HandleFunc("/v2/auth/revoke", revokeHandler)
	http.HandleFunc("/internal/auth/validate", validateHandler)

	http.ListenAndServe(":"+port, nil)
}
