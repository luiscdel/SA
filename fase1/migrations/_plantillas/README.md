# Plantillas SQL (A2)

Plantillas que cada módulo copia a su carpeta `migrations/<modulo>/` y adapta
reemplazando `<esquema>` por el nombre de su esquema (`catalogo`, `inventario`,
`ordenes`, `pagos` o `notificaciones`).

| Plantilla | Propósito |
|---|---|
| `outbox.sql` | Tabla `outbox` para el patrón Outbox (ADR-0020) |
| `eventos_procesados.sql` | Marca de idempotencia de consumidores |

## Reglas

- La tabla `outbox` vive en el esquema del módulo que publica; no se comparte
  entre módulos ni tiene foreign keys hacia otros esquemas.
- El `payload` es JSONB. El publicador lo serializa a Avro fuera de la
  transacción de negocio (ADR-0020).
- `publicado_en IS NULL` identifica las filas pendientes; el índice
  `outbox_pendientes` cubre esa lectura con `FOR UPDATE SKIP LOCKED`.
- `eventos_procesados` se inserta con `ON CONFLICT DO NOTHING` dentro de la
  misma transacción que aplica el cambio de estado del manejador.
- Ajustar los nombres de archivo al esquema de migraciones que use el equipo;
  estas plantillas no se ejecutan solas.

## Validación

Con un PostgreSQL disponible:

```bash
psql "$DSN" -c 'CREATE SCHEMA IF NOT EXISTS inventario'
sed 's/<esquema>/inventario/g' migrations/_plantillas/outbox.sql | psql "$DSN"
sed 's/<esquema>/inventario/g' migrations/_plantillas/eventos_procesados.sql | psql "$DSN"
```
