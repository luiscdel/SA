// Package errores define los errores de dominio y su traducción a códigos
// gRPC. Solo los errores conocidos se traducen; el resto es INTERNAL.
package errores

import (
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
)

// NoAutenticado indica que falta el token o no es válido.
type NoAutenticado struct {
	Motivo string
}

func (e *NoAutenticado) Error() string {
	if e.Motivo == "" {
		return "no autenticado"
	}
	return "no autenticado: " + e.Motivo
}

// Prohibido indica que el rol es insuficiente o el recurso es ajeno.
type Prohibido struct {
	Motivo string
}

func (e *Prohibido) Error() string {
	if e.Motivo == "" {
		return "prohibido"
	}
	return "prohibido: " + e.Motivo
}

// NoEncontrado indica que el recurso no existe.
type NoEncontrado struct {
	Recurso string
	ID      string
}

func (e *NoEncontrado) Error() string {
	if e.ID == "" {
		return fmt.Sprintf("%s no encontrado", e.Recurso)
	}
	return fmt.Sprintf("%s no encontrado: %s", e.Recurso, e.ID)
}

// Invalido indica una entrada inválida.
type Invalido struct {
	Motivo string
}

func (e *Invalido) Error() string {
	if e.Motivo == "" {
		return "entrada inválida"
	}
	return "entrada inválida: " + e.Motivo
}

// AforoAgotado indica que no quedan cupos en la zona.
type AforoAgotado struct {
	ZonaID string
}

func (e *AforoAgotado) Error() string {
	if e.ZonaID == "" {
		return "aforo agotado"
	}
	return "aforo agotado en la zona " + e.ZonaID
}

// EstadoInvalido indica que el recurso no está en el estado requerido.
type EstadoInvalido struct {
	Recurso string
	Estado  string
}

func (e *EstadoInvalido) Error() string {
	if e.Estado == "" {
		return fmt.Sprintf("estado inválido de %s", e.Recurso)
	}
	return fmt.Sprintf("estado inválido de %s: %s", e.Recurso, e.Estado)
}

// YaExiste indica un conflicto de unicidad (por ejemplo, una orden repetida).
type YaExiste struct {
	Recurso string
}

func (e *YaExiste) Error() string {
	return fmt.Sprintf("%s ya existe", e.Recurso)
}

// ACodigoGRPC traduce un error de dominio al código gRPC de contratos.md.
// Un error desconocido (o nil envuelto de forma no reconocida) es INTERNAL.
func ACodigoGRPC(err error) codes.Code {
	if err == nil {
		return codes.OK
	}

	var noAutenticado *NoAutenticado
	if errors.As(err, &noAutenticado) {
		return codes.Unauthenticated
	}

	var prohibido *Prohibido
	if errors.As(err, &prohibido) {
		return codes.PermissionDenied
	}

	var noEncontrado *NoEncontrado
	if errors.As(err, &noEncontrado) {
		return codes.NotFound
	}

	var invalido *Invalido
	if errors.As(err, &invalido) {
		return codes.InvalidArgument
	}

	var aforoAgotado *AforoAgotado
	if errors.As(err, &aforoAgotado) {
		return codes.ResourceExhausted
	}

	var estadoInvalido *EstadoInvalido
	if errors.As(err, &estadoInvalido) {
		return codes.FailedPrecondition
	}

	var yaExiste *YaExiste
	if errors.As(err, &yaExiste) {
		return codes.AlreadyExists
	}

	return codes.Internal
}
