package seguridad

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestJWKSConTokenRealDeReportes(t *testing.T) {
	token := os.Getenv("TICKETERA_TOKEN_PRUEBA")
	if token == "" {
		t.Skip("requiere un token local de servicio-reportes")
	}

	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()

	const emisor = "http://localhost:8080/realms/ticketera"
	verificador, err := NuevoVerificadorJWKS(
		ctx, emisor, "servicio-catalogo",
		emisor+"/protocol/openid-connect/certs",
	)
	if err != nil {
		t.Fatal(err)
	}

	roles, err := verificador.Verificar(token)
	switch {
	case err == nil:
		t.Logf("Firma y claims válidos para Catálogo. Roles recibidos: %v", roles)
	case errors.Is(err, jwt.ErrTokenInvalidAudience):
		t.Log("Firma verificada. El token de Reportes fue rechazado por audiencia.")
	default:
		t.Fatalf("resultado inesperado al verificar el token de Reportes: %v", err)
	}
}
