#!/bin/sh
set -eu
BOOT="${KAFKA_BOOTSTRAP:-kafka:9092}"
KT=/opt/kafka/bin/kafka-topics.sh

# nombre|particiones|retención en ms
while IFS='|' read -r nombre particiones retencion; do
  [ -z "$nombre" ] && continue
  "$KT" --bootstrap-server "$BOOT" --create --if-not-exists \
        --topic "$nombre" --partitions "$particiones" --replication-factor 1 \
        --config retention.ms="$retencion"
done <<LISTA
inventario.reserva-creada|3|604800000
ordenes.orden-creada|3|604800000
pagos.pago-aprobado|3|604800000
pagos.pago-rechazado|3|604800000
notificaciones.boleto-emitido|3|604800000
inventario.reserva-expirada|3|604800000
dlq.inventario|1|1209600000
dlq.ordenes|1|1209600000
dlq.pagos|1|1209600000
dlq.notificaciones|1|1209600000
LISTA