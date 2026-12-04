package seguridad

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"
)

func motivoToken(err error) string {
	switch {
	case errors.Is(err, jwt.ErrTokenSignatureInvalid):
		return "firma_invalida"
	case errors.Is(err, jwt.ErrTokenUnverifiable):
		return "firma_no_verificable"
	case errors.Is(err, jwt.ErrTokenInvalidIssuer):
		return "emisor_incorrecto"
	case errors.Is(err, jwt.ErrTokenInvalidAudience):
		return "audiencia_incorrecta"
	case errors.Is(err, jwt.ErrTokenExpired):
		return "token_vencido"
	case errors.Is(err, jwt.ErrTokenRequiredClaimMissing):
		return "claim_requerido_ausente"
	default:
		return "token_invalido"
	}
}
