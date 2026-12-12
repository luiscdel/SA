#!/usr/bin/env bash
# Crea roles, bases y los 5 esquemas de la Ticketera (ADR-0003).
#
# Lo ejecuta la imagen oficial de Postgres una sola vez, cuando el volumen de
# datos está vacío. Debe correr después de cualquier script que cree la base.
set -euo pipefail

: "${POSTGRES_USER:?POSTGRES_USER no definido}"
: "${POSTGRES_DB:?POSTGRES_DB no definido}"
: "${TICKET_DB_NAME:?TICKET_DB_NAME no definido}"
: "${TICKET_USERNAME:?TICKET_USERNAME no definido}"
: "${TICKET_PASSWORD:?TICKET_PASSWORD no definido}"
: "${KC_DB_NAME:?KC_DB_NAME no definido}"
: "${KC_DB_USERNAME:?KC_DB_USERNAME no definido}"
: "${KC_DB_PASSWORD:?KC_DB_PASSWORD no definido}"

PSQL=(psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB")

crear_rol() {
	local rol="$1" pass="$2"
	if [ "$("${PSQL[@]}" -tAc "SELECT 1 FROM pg_roles WHERE rolname = '${rol}'")" != "1" ]; then
		echo "Creando rol ${rol}"
		"${PSQL[@]}" -c "CREATE ROLE \"${rol}\" LOGIN PASSWORD '${pass}';"
	else
		echo "Rol ${rol} ya existe"
	fi
}

crear_base() {
	local base="$1" duenio="$2"
	if [ "$("${PSQL[@]}" -tAc "SELECT 1 FROM pg_database WHERE datname = '${base}'")" != "1" ]; then
		echo "Creando base ${base}"
		"${PSQL[@]}" -c "CREATE DATABASE \"${base}\" OWNER \"${duenio}\";"
	else
		echo "Base ${base} ya existe"
	fi
}

crear_rol "$TICKET_USERNAME" "$TICKET_PASSWORD"
crear_rol "$KC_DB_USERNAME" "$KC_DB_PASSWORD"
crear_base "$TICKET_DB_NAME" "$TICKET_USERNAME"
crear_base "$KC_DB_NAME" "$KC_DB_USERNAME"

# Un esquema por módulo. Sin foreign keys entre esquemas (ADR-0003).
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$TICKET_DB_NAME" <<-EOSQL
	CREATE SCHEMA IF NOT EXISTS catalogo       AUTHORIZATION "${TICKET_USERNAME}";
	CREATE SCHEMA IF NOT EXISTS inventario     AUTHORIZATION "${TICKET_USERNAME}";
	CREATE SCHEMA IF NOT EXISTS ordenes        AUTHORIZATION "${TICKET_USERNAME}";
	CREATE SCHEMA IF NOT EXISTS pagos          AUTHORIZATION "${TICKET_USERNAME}";
	CREATE SCHEMA IF NOT EXISTS notificaciones AUTHORIZATION "${TICKET_USERNAME}";
EOSQL

echo "Esquemas de la Ticketera listos en la base ${TICKET_DB_NAME}."
