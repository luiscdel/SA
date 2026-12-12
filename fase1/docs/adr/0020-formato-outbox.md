# ADR-0020: Formato de la tabla outbox

- **Estado:** Aceptado
- **Fecha:** 2026-12-11
- **Decidido por:** Carril A

## Contexto

Cada cambio de estado debe publicarse a Kafka junto con su evento. Serializar a
Avro exige conocer el id de esquema de Schema Registry, y no conviene depender
de ese servicio dentro de la transacción de negocio.

## Decisión

El `payload` de la outbox se guarda como **JSONB**. La serialización a Avro
(formato Confluent: byte mágico `0`, id de esquema en 4 bytes y datos) ocurre en
el **publicador en segundo plano**, fuera de la transacción de negocio.

## Alternativas consideradas

- **Payload Avro binario desde el caso de uso:** obliga a resolver el id de
  esquema dentro de la transacción y acopla el negocio al Schema Registry.

## Consecuencias

- Un dato incompatible con el esquema falla al **publicar**, no al guardar; se
  cubre con una prueba de contrato struct ↔ `.avsc`.
- El publicador resuelve los ids de esquema al arrancar y falla rápido si falta
  alguno.

## Cómo verificarlo

Un evento insertado en la outbox aparece en Kafka con bytes Avro decodificables
por el esquema registrado, y la prueba de contrato pasa para los 6 eventos.
