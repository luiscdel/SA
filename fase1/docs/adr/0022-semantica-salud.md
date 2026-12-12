# ADR-0022: Semántica del health check

- **Estado:** Aceptado
- **Fecha:** 2026-12-11
- **Decidido por:** Carril A

## Contexto

Durante la calificación el auxiliar detendrá Kafka o vaciará Redis. El monolito
debe seguir aceptando reservas y acumulando eventos en la outbox aunque esas
dependencias fallen.

## Decisión

- **PostgreSQL** decide la salud general: sin base de datos no se puede operar.
- **Kafka** y **Redis** se reportan como subservicios (`kafka`, `redis`) y **no**
  ponen el servicio general en `NOT_SERVING`.
- El subcomando `/monolito healthcheck` consulta `grpc.health.v1` y sale con 0
  o 1.

## Alternativas consideradas

- **Incluir Kafka/Redis en la salud general:** un fallo esperado (caos) marcaría
  el contenedor como no sano y Reiniciaría el servicio innecesariamente.

## Consecuencias

- El compose no reinicia el monolito cuando cae Kafka o Redis.
- Los fallos de Kafka/Redis se ven en los subservicios y en los logs.

## Cómo verificarlo

Con Kafka detenido, el servicio general sigue `SERVING`; el subservicio `kafka`
reporta el fallo y las reservas se acumulan en la outbox.
