package seguridad

import (
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestVerificarAudienciaDelCatalogo(t *testing.T) {
	const emisor = "https://identidad.example/realms/ticketera"

	llave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	verificador, err := NuevoVerificador(emisor, "servicio-catalogo",
		func(_ *jwt.Token) (any, error) { return &llave.PublicKey, nil })
	if err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nombre    string
		audiencia []string
		valido    bool
	}{
		{"incluye al catálogo", []string{"account", "servicio-catalogo"}, true},
		{"solo account", []string{"account"}, false},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			claims := jwt.MapClaims{
				"iss":          emisor,
				"aud":          caso.audiencia,
				"exp":          time.Now().Add(5 * time.Minute).Unix(),
				"realm_access": map[string]any{"roles": []string{"comprador"}},
			}
			token, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(llave)
			if err != nil {
				t.Fatal(err)
			}

			roles, err := verificador.Verificar(token)
			if !caso.valido {
				if !errors.Is(err, jwt.ErrTokenInvalidAudience) {
					t.Fatalf("se esperaba un error de audiencia, se obtuvo %v", err)
				}
				return
			}

			if err != nil {
				t.Fatal(err)
			}
			if len(roles) != 1 || roles[0] != "comprador" {
				t.Fatalf("roles inesperados: %v", roles)
			}
		})
	}
}

func TestVerificarExpiracionConAudienciaCorrecta(t *testing.T) {
	const emisor = "https://identidad.example/realms/ticketera"
	const audiencia = "servicio-catalogo"

	llave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	verificador, err := NuevoVerificador(emisor, audiencia,
		func(_ *jwt.Token) (any, error) { return &llave.PublicKey, nil })
	if err != nil {
		t.Fatal(err)
	}

	ahora := time.Now()
	casos := []struct {
		nombre     string
		expiracion time.Time
		errDeseado error
	}{
		{"vigente", ahora.Add(5 * time.Minute), nil},
		{"vencido", ahora.Add(-time.Minute), jwt.ErrTokenExpired},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			claims := jwt.MapClaims{
				"iss":          emisor,
				"aud":          audiencia,
				"exp":          caso.expiracion.Unix(),
				"realm_access": map[string]any{"roles": []string{"comprador"}},
			}

			token, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(llave)
			if err != nil {
				t.Fatal(err)
			}

			roles, err := verificador.Verificar(token)
			if !errors.Is(err, caso.errDeseado) {
				t.Fatalf("se esperaba %v, se obtuvo %v", caso.errDeseado, err)
			}

			if caso.errDeseado == nil {
				if len(roles) != 1 || roles[0] != "comprador" {
					t.Fatalf("roles inesperados para token vigente: %v", roles)
				}
			} else if len(roles) != 0 {
				t.Fatalf("el verificador devolvió roles para un token vencido: %v", roles)
			}
		})
	}
}

func TestVerificarRechazaFirmaEmisorYExpiracionAusente(t *testing.T) {
	const emisor = "https://identidad.example/realms/ticketera"
	const audiencia = "servicio-catalogo"

	llaveConfiable, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	otraLlave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	verificador, err := NuevoVerificador(emisor, audiencia,
		func(_ *jwt.Token) (any, error) { return &llaveConfiable.PublicKey, nil })
	if err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nombre     string
		llave      *rsa.PrivateKey
		emisor     string
		incluirExp bool
		errDeseado error
	}{
		{"firma incorrecta", otraLlave, emisor, true, jwt.ErrTokenSignatureInvalid},
		{"emisor incorrecto", llaveConfiable, "https://otro.example", true, jwt.ErrTokenInvalidIssuer},
		{"sin expiracion", llaveConfiable, emisor, false, jwt.ErrTokenRequiredClaimMissing},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			claims := jwt.MapClaims{
				"iss":          caso.emisor,
				"aud":          audiencia,
				"realm_access": map[string]any{"roles": []string{"comprador"}},
			}
			if caso.incluirExp {
				claims["exp"] = time.Now().Add(5 * time.Minute).Unix()
			}

			token, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(caso.llave)
			if err != nil {
				t.Fatal(err)
			}

			roles, err := verificador.Verificar(token)
			if !errors.Is(err, caso.errDeseado) {
				t.Fatalf("se esperaba %v, se obtuvo %v", caso.errDeseado, err)
			}
			if len(roles) != 0 {
				t.Fatalf("el verificador devolvió roles para un token rechazado: %v", roles)
			}
		})
	}
}
