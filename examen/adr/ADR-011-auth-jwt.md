# ADR-011 - Validación centralizada de JWT mediante auth-svc

## Estado

Aceptado.

## Contexto

La variante C requiere incorporar autenticación y autorización basada en JWT para todas las rutas expuestas bajo `/v2/*` sin modificar el monolito PocketBase.

La arquitectura actual utiliza un API Gateway Nginx en la VM manager y varios microservicios desacoplados desplegados en el nodo worker. Es necesario proteger todas las rutas de los servicios sin duplicar lógica de autenticación en cada uno de ellos.

## Decisión

Se implementará un nuevo servicio denominado `auth-svc` encargado de emitir, validar y revocar tokens JWT.

La validación será centralizada en el API Gateway mediante el mecanismo `auth_request` de Nginx. Antes de reenviar una solicitud al microservicio de destino, Nginx consultará a `auth-svc` para validar:

- firma del token
- expiración
- revocación del jti
- scopes requeridos

Los microservicios de negocio (`search-svc`, `audit-svc`, `export-svc`) no implementarán validación JWT propia.

## Alternativa descartada

Validar JWT dentro de cada microservicio.

Esta alternativa fue descartada porque obliga a duplicar la lógica de autenticación y autorización en todos los servicios, incrementa el acoplamiento y dificulta el mantenimiento.

## Consecuencias positivas

- Autenticación centralizada.
- Menor complejidad en los microservicios.
- Comportamiento uniforme ante errores de autenticación.
- Cumplimiento directo del requisito R3.
- Facilidad para incorporar nuevos servicios protegidos.

## Consecuencias negativas

- auth-svc se convierte en una dependencia crítica.
- Se añade una validación adicional por petición protegida.
- Se introduce una pequeña latencia adicional respecto a una validación local.

## Comportamiento ante fallos

Si auth-svc no responde, Nginx devolverá HTTP 503 en las rutas protegidas.

No se permitirá el acceso en ausencia de validación.

El monolito PocketBase continuará funcionando de forma independiente.
