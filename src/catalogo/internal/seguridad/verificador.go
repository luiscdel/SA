package seguridad

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"
)

type claimsAcceso struct {
	jwt.RegisteredClaims
	RealmAccess struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
}

type Verificador struct {
	parser      *jwt.Parser
	buscarLlave jwt.Keyfunc
}

func NuevoVerificador(emisor, audiencia string, buscarLlave jwt.Keyfunc) (*Verificador, error) {
	if emisor == "" || audiencia == "" || buscarLlave == nil {
		return nil, errors.New("se requieren emisor, audiencia y proveedor de llaves")
	}

	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer(emisor),
		jwt.WithAudience(audiencia),
		jwt.WithExpirationRequired(),
	)

	return &Verificador{parser: parser, buscarLlave: buscarLlave}, nil
}

func (v *Verificador) Verificar(tokenTexto string) ([]string, error) {
	claims := &claimsAcceso{}

	_, err := v.parser.ParseWithClaims(tokenTexto, claims, v.buscarLlave)
	if err != nil {
		return nil, err
	}
	return claims.RealmAccess.Roles, nil
}
