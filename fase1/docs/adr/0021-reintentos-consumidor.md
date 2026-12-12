# ADR-0021: Reintentos del consumidor

- **Estado:** Aceptado
- **Fecha:** 2026-12-11
- **Decidido por:** Carril A

## Contexto

Kafka entrega al menos una vez y puede adelantar eventos entre tópicos (por
ejemplo, `BoletoEmitido` antes de que la orden esté `PAGADA`). Los mensajes
venenosos no deben bloquear una partición indefinidamente.

## Decisión

- `nil`: confirmar el offset.
- `ErrReintentable`: reintentar con backoff corto hasta **5 intentos**; al
  agotarlos, enviar a la DLQ y confirmar el offset.
- `ErrDescartable` o error de decodificación: enviar a la DLQ de inmediato y
  confirmar el offset.
- Cualquier otro error se trata como reintentable.

La DLQ conserva los headers `error_motivo`, `error_intentos`, tópico, partición y
offset de origen.

## Alternativas consideradas

- **Reintentos infinitos:** bloquea la partición y oculta el problema.
- **Sin reintentos:** descarta eventos adelantados legítimos.

## Consecuencias

- El consumo siempre avanza; un mensaje problemático queda trazable en la DLQ.
- Los manejadores deben clasificar correctamente sus errores.

## Cómo verificarlo

`ErrReintentable` se reintenta 5 veces y luego llega a la DLQ; un mensaje
corrupto va a la DLQ y el consumo continúa con el siguiente.
