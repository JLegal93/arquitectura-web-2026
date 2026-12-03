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
