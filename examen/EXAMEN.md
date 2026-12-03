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
curl -k -i https://proyecto-web.local/api/search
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
curl -k -i https://proyecto-web.local/api/search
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
