# Matriz de permisos – API de Catálogo de Eventos

## Roles

| Rol | Usuario de prueba | Descripción |
|---|---|---|
| `comprador` | `BuyerUser` | Consulta el catálogo. |
| `organizador` | `OrganizerUser` | Consulta y crea eventos. |
| `administrador` | `AdminUser` | Consulta, crea y cancela eventos. |

Los roles **no son jerárquicos**: `administrador` no incluye `organizador`. Se deben listar ambos roles de forma explícita.

El token del `servicio-reportes` (Client Credentials) se comporta como `organizador`, siempre que ese rol
esté asignado a su service account en el seed del realm.

## Matriz de permisos

| Endpoint | operationId | comprador | organizador | administrador |
|---|---|:-:|:-:|:-:|
| `GET /eventos` | `listarEventos` | SI | SI | SI |
| `GET /eventos/{id}` | `obtenerEvento` | SI | SI | SI |
| `POST /eventos` | `crearEvento` | NO | SI | SI |
| `POST /eventos/{id}/cancelar` | `cancelarEvento` | NO | NO | SI |

## 3. Respuesta esperada por rol

| Endpoint | comprador | organizador | administrador | Sin token, vencido o `aud` incorrecto |
|---|---|---|---|---|
| `GET /eventos` | 200 | 200 | 200 | 401 |
| `GET /eventos/{id}` | 200 (404 si no existe) | 200 (404) | 200 (404) | 401 |
| `POST /eventos` | 403 | 201 (400 si el cuerpo es inválido) | 201 (400) | 401 |
| `POST /eventos/{id}/cancelar` | 403 | 403 | 200 (404 si no existe) | 401 |

El 401 incluye el encabezado `WWW-Authenticate: Bearer`.

## Orden de evaluación

1. **Autenticación (401):** el middleware valida firma (JWKS de Keycloak), `iss`, `aud = servicio-catalogo` y `exp`.
2. **Autorización (403):** busca la regla por método y ruta, y compara los roles del token
   (`realm_access.roles`) con los permitidos. Sin intersección → 403.
3. **Handler:** solo si pasó los dos pasos anteriores; es quien produce 400 o 404.

Consecuencias:

- Un `comprador` que envía un cuerpo inválido a `POST /eventos` recibe **403**, no 400.
- Un `comprador` que cancela un evento inexistente recibe **403**, no 404 (no se revela qué IDs existen).
- Un token con `aud` distinto a `servicio-catalogo` recibe **401**, no 403.
- El token puede traer otros roles (`offline_access`, `default-roles-ticketera`); no estorban, porque solo se
  comparan los roles de la regla.
- Una ruta sin regla se **deniega por defecto**.




