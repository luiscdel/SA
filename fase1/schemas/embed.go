// Package schemas embebe los contratos Avro en el binario para que el
// publicador de outbox conozca los esquemas sin leer archivos externos.
package schemas

import "embed"

// AvroFS contiene los seis esquemas .avsc registrados en Schema Registry.
//
//go:embed avro/*.avsc
var AvroFS embed.FS
