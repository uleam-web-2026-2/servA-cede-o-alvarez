package cola

import (
	"testing"
	"time"
)

func TestEsperaReintentoCreceConTope(t *testing.T) {
	if EsperaReintento(1) != 2*time.Second || EsperaReintento(3) != 6*time.Second {
		t.Fatalf("espera(1)=%v espera(3)=%v; se esperaba 2 s y 6 s", EsperaReintento(1), EsperaReintento(3))
	}
	if EsperaReintento(100) != 30*time.Second {
		t.Fatalf("espera(100)=%v; el tope es 30 s para que un pago pendiente se procese en menos de un minuto", EsperaReintento(100))
	}
}
