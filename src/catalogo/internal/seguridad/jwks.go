package seguridad

import (
	"context"
	"errors"
	"fmt"

	"github.com/MicahParks/keyfunc/v3"
)

func NuevoVerificadorJWKS(ctx context.Context, emisor, audiencia, urlJWKS string) (*Verificador, error) {
	if emisor == "" || audiencia == "" || urlJWKS == "" {
		return nil, errors.New("se requieren emisor, audiencia y URL de JWKS")
	}

	llaves, err := keyfunc.NewDefaultCtx(ctx, []string{urlJWKS})
	if err != nil {
		return nil, fmt.Errorf("inicializar proveedor JWKS: %w", err)
	}

	return NuevoVerificador(emisor, audiencia, llaves.Keyfunc)
}
