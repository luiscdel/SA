# Software Avanzado · Grupo 18

## Integrantes

| Nombre | Carné |
|---|---|
| Luis de León | 202212535 |
| Omar Vides | 201709146 |
| Nelson Cún | 201222010 |

## Práctica 1 · Ticketera

La Ticketera permite consultar, publicar y cancelar eventos de acuerdo con el rol del usuario. Keycloak centraliza la identidad de los usuarios y de los servicios. El Catálogo, desarrollado en Go, expone una API REST y verifica el token de acceso en cada solicitud. El Servicio de Reportes, desarrollado en Java con Spring Boot, consulta el Catálogo con su propia identidad para elaborar un resumen de eventos por fecha.

### Control de acceso al Catálogo

El middleware verifica la firma del JWT con las llaves públicas de Keycloak y comprueba el emisor, la audiencia y la expiración. A continuación, contrasta los roles de `realm_access.roles` con los permisos definidos para el método HTTP y la ruta solicitados. Cuando una identidad tiene varios roles, basta con que uno de ellos autorice la operación.

| Operación | Comprador | Organizador | Administrador |
|---|---|---|---|
| Listar eventos · `GET /eventos` | Permitido | Permitido | Permitido |
| Consultar un evento · `GET /eventos/{id}` | Permitido | Permitido | Permitido |
| Crear un evento · `POST /eventos` | Denegado | Permitido | Permitido |
| Cancelar un evento · `POST /eventos/{id}/cancelar` | Denegado | Denegado | Permitido |

La creación devuelve `201 Created` con el identificador asignado y el estado inicial `activo`. Las consultas correctas devuelven `200 OK`. Si el catálogo está vacío, el listado contiene un arreglo vacío (`[]`). La cancelación devuelve `200 OK`, conserva el identificador del evento y actualiza su estado a `cancelado`. El evento permanece disponible tanto en el listado como en la consulta individual.

Cuando falta el token, ha vencido o falla su validación, el Catálogo responde `401 Unauthorized` e incluye el encabezado `WWW-Authenticate: Bearer`. Si el token es válido y sus roles carecen del permiso requerido, responde `403 Forbidden`.

[Contrato OpenAPI del Catálogo](openapi/catalogo.yaml) · [Pruebas de permisos por rol y operación](catalogo/internal/api/permisos_test.go)

### Decisión técnica · Vigencia y revocación de tokens

| Aspecto | Decisión y consecuencia |
|---|---|
| Validación local | El Catálogo verifica el JWT con las llaves públicas de Keycloak y autoriza cada operación con los roles registrados en el token al momento de su emisión. Esto evita consultar a Keycloak por los permisos del usuario en cada solicitud. |
| Retirada de un rol | Un cambio de roles en Keycloak se refleja en los tokens emitidos después del cambio. Un token anterior puede seguir autorizando la operación mientras conserve su validez. |
| Vigencia de cinco minutos | La vida corta del token limita el uso de un permiso retirado al tiempo que resta hasta su expiración. Por ejemplo, si un usuario pierde su rol de `organizador` un minuto después de recibir el token, podría seguir creando eventos con él durante los cuatro minutos restantes. |
| Revocación inmediata | Si el sistema requiriera invalidación inmediata, el Catálogo tendría que consultar un estado de revocación actualizado en cada solicitud. Una alternativa sería mantener una lista compartida de tokens revocados, con el costo de almacenar ese estado y consultarlo antes de autorizar la operación. |

[Implementación del verificador JWT](catalogo/internal/seguridad/verificador.go) · [RFC 7009, sección 3: revocación de tokens](https://www.rfc-editor.org/rfc/rfc7009#section-3)
