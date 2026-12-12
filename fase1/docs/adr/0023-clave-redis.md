# ADR-0023: Clave de idempotencia en Redis

- **Estado:** Aceptado
- **Fecha:** 2026-12-11
- **Decidido por:** Carril A

## Contexto

La idempotencia de consumidores tiene una capa rápida en Redis y una capa de
garantía en PostgreSQL. Redis puede vaciarse en vivo sin romper la corrección.

## Decisión

- Clave `evento:{consumidor}:{evento_id}` con `SET NX EX 86400` (24 h).
- La marca se escribe **después** del commit de la transacción que ya insertó en
  `eventos_procesados` y aplicó el cambio de estado.
- Si Redis falla o está vacío, el consumidor continúa usando solo PostgreSQL y
  el log lo advierte.

## Alternativas consideradas

- **Marcar en Redis antes del commit:** puede marcar como procesado algo que
  luego falla y se revierte.
- **Depender solo de Redis:** se rompe al vaciarlo (escenario de caos).

## Consecuencias

- Redis es una optimización; la corrección la garantiza PostgreSQL.
- Tras un `FLUSHALL` se pierde la caché, no la corrección.

## Cómo verificarlo

Reenviar 10 veces el mismo evento produce un solo efecto, también tras
`FLUSHALL` y con Redis detenido.
