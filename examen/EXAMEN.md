## Datos de la entrega

- **Variante:** C
- **Rama de origen del TP II:** `main`
- **Commit base:** `54a5fcd1588418e03fccd6eaab211510137c3d13`
- **Rama de entrega:** `Primer-Final-CNA`
# Parte 1 - Diseño

## ADR-011

Archivo:
adr/ADR-011-auth-jwt.md

Decisión principal:
Validación centralizada de JWT mediante auth-svc utilizando auth_request en Nginx.

Justificación:
Se evita duplicar lógica de autenticación en search-svc, audit-svc y export-svc. El gateway se convierte en el único punto de control de acceso.

## Contrato

Archivo:
contratos/auth.openapi.yaml

Se incorpora:

- POST /v2/auth/token
- POST /v2/auth/revoke

Se define bearerAuth mediante JWT y los scopes:

- search:read
- audit:read
- export:read
- export:write

## Diagrama de secuencia

Archivo:
diagramas/jwt-auth-flow.mmd

Incluye:

- autenticación exitosa
- token inválido
- scope insuficiente
- caída de auth-svc (503)

# Parte 2 – Implementación

## R1 – Emisión de JWT mediante Client Credentials

Se implementó un nuevo microservicio denominado `auth-svc`.

Endpoint implementado:

```text
POST /v2/auth/token
```

Características implementadas:

- Validación de `client_id`.
- Validación de `client_secret`.
- Protección de secretos mediante bcrypt.
- Emisión de JWT firmado con HS256.
- Tiempo de expiración de 15 minutos.
- Inclusión de los claims:
  - sub
  - scope
  - iat
  - exp
  - jti

Clientes de prueba implementados:

- search-reader
- auditor
- exporter

### Evidencia

```bash
curl -X POST http://localhost:8084/v2/auth/token \
-H "Content-Type: application/json" \
-d '{"client_id":"search-reader","client_secret":"search-secret"}'
```

Resultado:

Se obtuvo un JWT válido y se verificaron correctamente los claims requeridos por la consigna mediante jwt.io.

---

## R2 – Protección de Endpoints

Se integró el API Gateway Nginx con `auth-svc` utilizando validación previa mediante `auth_request`.

Comportamientos verificados:

- Sin token → 401 Unauthorized.
- Token inválido → 401 Unauthorized.
- Token válido → 200 OK.

### Evidencia

```bash
curl -k -i https://proyecto-web.local/v2/search
```

Resultado:

```text
HTTP/1.1 401 Unauthorized
```

---

## R3 – Comportamiento ante caída de auth-svc

Se configuró el Gateway para bloquear el acceso cuando `auth-svc` no se encuentra disponible.

Comportamiento verificado:

- auth-svc detenido → 503 Service Temporarily Unavailable.
- Ninguna petición protegida fue aceptada durante la caída.

### Evidencia

```bash
curl -k -i https://proyecto-web.local/v2/search
```

Resultado:

```text
HTTP/1.1 503 Service Temporarily Unavailable
```

---

## R4 – Scopes y Revocación

Scopes implementados:

- search:read
- audit:read
- export:read
- export:write

Endpoint implementado:

```text
POST /v2/auth/revoke
```

Funcionalidad implementada:

- Revocación mediante jti.
- Validación de scopes.
- Rechazo de tokens revocados.
- Respuesta 403 para scopes insuficientes.

### Evidencias

Token revocado:

```bash
curl -X POST http://localhost:8084/v2/auth/revoke \
-H "Content-Type: application/json" \
-d '{"jti":"..."}'
```

Resultado:

```json
{
  "status":"revoked"
}
```

Validación posterior:

```bash
curl -i http://localhost:8084/internal/auth/validate \
-H "Authorization: Bearer TOKEN"
```

Resultado:

```text
HTTP/1.1 401 Unauthorized
revoked token
```

Validación de scope incorrecto:

```text
HTTP/1.1 403 Forbidden
```

---

## R5 – Métricas y Observabilidad

Se implementó el endpoint:

```text
/metrics
```

Métricas expuestas:

- auth_requests_total{result}
- auth_tokens_issued_total

### Evidencia

```bash
curl http://localhost:8084/metrics
```

Resultado:

```text
auth_requests_total{result="success"} 1
auth_tokens_issued_total 1
```
## Artefactos implementados

### Nuevo microservicio

Se desarrolló un nuevo servicio de autenticación:

```text
examen/services/auth-svc/main.go
```

Funcionalidades implementadas:

- Emisión de JWT mediante Client Credentials.
- Validación de credenciales con bcrypt.
- Inclusión de claims requeridos (`sub`, `scope`, `iat`, `exp`, `jti`).
- Validación de tokens.
- Revocación mediante `jti`.
- Validación de scopes.
- Exposición de métricas de autenticación.

### Configuración del API Gateway

Archivo documentado:

```text
examen/nginx/default.conf
```

Modificaciones realizadas:

- Integración mediante `auth_request`.
- Protección de rutas del gateway.
- Respuesta `401 Unauthorized` para token ausente o inválido.
- Respuesta `403 Forbidden` para scope insuficiente.
- Respuesta `503 Service Unavailable` cuando `auth-svc` no está disponible.
- Uso de `WWW-Authenticate: Bearer` para errores de autenticación.

# Parte 3 – Pruebas

Durante la validación de la Variante C se realizaron pruebas funcionales sobre `auth-svc` y su integración con el API Gateway.

Obtención de token mediante Client Credentials:

```bash
curl -X POST http://localhost:8084/v2/auth/token \
-H "Content-Type: application/json" \
-d '{"client_id":"search-reader","client_secret":"search-secret"}'
```

Resultado:

```json
{
  "access_token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzY29wZSI6InNlYXJjaDpyZWFkIiwic3ViIjoic2VhcmNoLXJlYWRlciIsImV4cCI6MTc5NjI2NjQyMCwiaWF0IjoxNzk2MjY1NTIwLCJqdGkiOiJzZWFyY2gtcmVhZGVyLTIwMjYxMjAzMDIzODQwIn0.au4t0L0Ut917hocSxuAs9Bz_O3fXL06rm2NUrJWvKd0",
  "expires_in":900,
  "token_type":"Bearer"
}
```

Claims verificados:

```json
{
  "scope":"search:read",
  "sub":"search-reader",
  "exp":1796266420,
  "iat":1796265520,
  "jti":"search-reader-20261203023840"
}
```

Validación de acceso con token válido:

```bash
curl -i http://localhost:8084/internal/auth/validate \
-H "Authorization: Bearer $TOKEN" \
-H "X-Required-Scope: search:read"
```

Resultado:

```text
HTTP/1.1 200 OK
```

Validación con token inválido:

```bash
curl -i http://localhost:8084/internal/auth/validate \
-H "Authorization: Bearer invalido"
```

Resultado:

```text
HTTP/1.1 401 Unauthorized

invalid token
```

Validación con scope insuficiente:

```bash
curl -i http://localhost:8084/internal/auth/validate \
-H "Authorization: Bearer $TOKEN" \
-H "X-Required-Scope: export:write"
```

Resultado:

```text
HTTP/1.1 403 Forbidden

forbidden
```

Revocación de token mediante jti:

```bash
curl -X POST http://localhost:8084/v2/auth/revoke \
-H "Content-Type: application/json" \
-d '{"jti":"search-reader-20261203024147"}'
```

Resultado:

```json
{
  "jti":"search-reader-20261203024147",
  "status":"revoked"
}
```

Validación de token revocado:

```bash
curl -i http://localhost:8084/internal/auth/validate \
-H "Authorization: Bearer $TOKEN" \
-H "X-Required-Scope: search:read"
```

Resultado:

```text
HTTP/1.1 401 Unauthorized

revoked token
```

Prueba de indisponibilidad de `auth-svc` mediante detención del servicio:

```bash
curl -k -i https://proyecto-web.local/v2/search
```

Resultado:

```text
HTTP/1.1 503 Service Temporarily Unavailable
```

Las pruebas verifican correctamente la emisión de JWT, validación de credenciales, validación de scopes, revocación por jti y el comportamiento del Gateway ante la caída de `auth-svc`.

# Parte 4 – Evidencia Operativa

## EX-C-E1 – Validación funcional y operativa

Arquitectura utilizada durante las pruebas:

```text
VM-1 (192.168.1.25)
- Nginx Gateway
- HTTPS
- PocketBase

VM-2 (192.168.1.26)
- auth-svc
```

### Tabla de llamadas HTTPS reales

| Evidencia | Endpoint | HTTP | client_id | jti |
|-----------|----------|------|-----------|-----|
| EX-C-E1-01 | /v2/search | 200 | search-reader | search-reader-20261203045314 |
| EX-C-E1-02 | /v2/search | 401 | N/A | N/A |
| EX-C-E1-03 | /internal/auth/validate | 403 | search-reader | search-reader-20261203045314 |
| EX-C-E1-04 | /v2/search | 503 | search-reader | search-reader-20261203045314 |
| EX-C-E1-05 | /v2/search | 403 | auditor | auditor-20261203050614 |
| EX-C-E1-06 | /v2/export | 403 | auditor | auditor-20261203050614 |
| EX-C-E1-07 | /v2/search | 403 | exporter | exporter-20261203050940 |
| EX-C-E1-08 | /v2/search | 401 | N/A | N/A |
| EX-C-E1-09 | /internal/auth/validate | 200 | exporter | exporter-20261203050940 |
| EX-C-E1-10 | /internal/auth/validate | 200 | exporter | exporter-20261203050940 |

### JWT utilizados

#### search-reader

```json
{
  "scope": "search:read",
  "sub": "search-reader",
  "exp": 1796274494,
  "iat": 1796273594,
  "jti": "search-reader-20261203045314"
}
```

#### auditor

```json
{
  "scope": "audit:read",
  "sub": "auditor",
  "exp": 1796275274,
  "iat": 1796274374,
  "jti": "auditor-20261203050614"
}
```

#### exporter

```json
{
  "scope": "export:read export:write",
  "sub": "exporter",
  "exp": 1796275480,
  "iat": 1796274580,
  "jti": "exporter-20261203050940"
}
```

### Medición de rendimiento

#### Con validación JWT habilitada

```bash
ab -n 100 -c 1 \
-H "Authorization: Bearer $TOKEN" \
-k https://proyecto-web.local/v2/search
```

Resultado:

```text
Requests per second: 112.42
Time per request: 8.895 ms
Failed requests: 0
p95: 18 ms
```

#### Sin validación JWT

```bash
ab -n 100 -c 1 \
-k https://proyecto-web.local/v2/search
```

Resultado:

```text
Requests per second: 212.91
Time per request: 4.697 ms
Failed requests: 0
p95: 6 ms
```

### Escenario de falla y recuperación

Prueba ejecutada:

```bash
while true
do
  date
  curl -k -s -o /dev/null -w "%{http_code}\n" \
  https://proyecto-web.local/v2/search \
  -H "Authorization: Bearer $TOKEN"
  sleep 2
done
```

Durante la ejecución se detuvo `auth-svc` en la VM-2.

Resultados observados:

```text
401
401
401
...
503
503
503
...
401
401
401
```

Durante la indisponibilidad de `auth-svc` ninguna petición fue aceptada por el Gateway.

Al restablecer el servicio, el Gateway volvió a aplicar correctamente la validación de autenticación.

### Archivos de evidencia

Los scripts utilizados durante las verificaciones operativas se almacenan en:

```text
examen/evidencia/jlegal@equipo-vm ~arquitectura-web-2026cnaservicesauth-svc.txt
```

para permitir la repetición de las pruebas descritas en este documento.
