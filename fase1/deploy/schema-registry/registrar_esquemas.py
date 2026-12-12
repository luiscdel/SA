"""Registra los esquemas Avro de la ticketera en Confluent Schema Registry.

Uso (dentro de Docker):
    python /init/registrar_esquemas.py

Lee la configuración del entorno:
    SCHEMA_REGISTRY_URL  URL del Schema Registry (por defecto http://localhost:8081)
    SCHEMAS_DIR          directorio con los .avsc (por defecto /schemas)

Solo usa la librería estándar de Python para no depender de paquetes extra en
la imagen `python:3.12-alpine`.
"""

import json
import os
import sys
import urllib.error
import urllib.request

SCHEMA_REGISTRY_URL = os.environ.get(
    "SCHEMA_REGISTRY_URL", "http://localhost:8081"
).rstrip("/")
SCHEMAS_DIR = os.environ.get("SCHEMAS_DIR", "/schemas")
COMPATIBILITY = "BACKWARD"

# Archivo .avsc -> subject. La estrategia TopicNameStrategy usa <topico>-value.
SUBJECTS = {
    "reserva_creada.avsc": "inventario.reserva-creada-value",
    "reserva_expirada.avsc": "inventario.reserva-expirada-value",
    "orden_creada.avsc": "ordenes.orden-creada-value",
    "pago_aprobado.avsc": "pagos.pago-aprobado-value",
    "pago_rechazado.avsc": "pagos.pago-rechazado-value",
    "boleto_emitido.avsc": "notificaciones.boleto-emitido-value",
}


def _peticion(metodo: str, ruta: str, cuerpo=None):
    """Ejecuta una petición HTTP contra el Schema Registry y devuelve el JSON."""
    datos = None
    cabeceras = {"Accept": "application/json"}
    if cuerpo is not None:
        datos = json.dumps(cuerpo).encode("utf-8")
        cabeceras["Content-Type"] = "application/vnd.schemaregistry.v1+json"

    peticion = urllib.request.Request(
        f"{SCHEMA_REGISTRY_URL}{ruta}",
        data=datos,
        headers=cabeceras,
        method=metodo,
    )
    try:
        with urllib.request.urlopen(peticion, timeout=10) as respuesta:
            contenido = respuesta.read()
            return json.loads(contenido) if contenido else {}
    except urllib.error.HTTPError as error:
        detalle = error.read().decode("utf-8", errors="replace")
        raise RuntimeError(
            f"{metodo} {ruta} -> HTTP {error.code}: {detalle}"
        ) from error


def registrar(subject: str, schema_str: str) -> int:
    """Registra el esquema bajo el subject dado y devuelve su schema_id."""
    respuesta = _peticion(
        "POST",
        f"/subjects/{subject}/versions",
        {"schema": schema_str, "schemaType": "AVRO"},
    )
    return respuesta["id"]


def main() -> None:
    if not os.path.isdir(SCHEMAS_DIR):
        sys.exit(f"SCHEMAS_DIR no existe: {SCHEMAS_DIR}")

    archivos = {
        nombre for nombre in os.listdir(SCHEMAS_DIR) if nombre.endswith(".avsc")
    }
    faltantes = sorted(set(SUBJECTS) - archivos)
    desconocidos = sorted(archivos - set(SUBJECTS))
    if faltantes:
        sys.exit(f"Faltan archivos .avsc: {', '.join(faltantes)}")
    if desconocidos:
        sys.exit(f"Esquemas sin subject definido en SUBJECTS: {', '.join(desconocidos)}")

    _peticion("PUT", "/config", {"compatibility": COMPATIBILITY})
    print(f"Compatibilidad global: {COMPATIBILITY}")

    for nombre in sorted(SUBJECTS):
        subject = SUBJECTS[nombre]
        with open(os.path.join(SCHEMAS_DIR, nombre), encoding="utf-8") as archivo:
            schema_str = archivo.read().strip()
        try:
            schema_id = registrar(subject, schema_str)
        except Exception as error:  # noqa: BLE001 - se reporta y se aborta
            print(f"ERROR {subject}: {error}", file=sys.stderr)
            sys.exit(1)
        print(f"OK    {subject} -> schema_id={schema_id}")

    print(f"\n{len(SUBJECTS)} esquemas registrados correctamente.")


if __name__ == "__main__":
    main()
