package cobros

import "context"

type PasarelaPrueba struct{}

func (PasarelaPrueba) Cobrar(_ context.Context, _ string, tarjeta string, _ int) (bool, string) {
	switch tarjeta {
	case "4242 4242 4242 4242":
		return true, ""
	case "4000 0000 0000 0002":
		return false, "la tarjeta fue rechazada"
	default:
		return false, "esa no es una tarjeta de prueba"
	}
}
