package seguridad

import (
	"context"
	"os"
	"testing"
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

	if _, err := verificador.Verificar(token); err != nil {
		t.Fatalf("el Catálogo debe aceptar el token de servicio-reportes: %v", err)
	}
}
