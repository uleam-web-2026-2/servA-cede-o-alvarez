package planes

import "testing"

func TestPuedePasarRespetaLaMaquinaDeEstados(t *testing.T) {
	casos := []struct {
		nombre string
		de     string
		a      string
		quiere bool
	}{
		{"solicitud pasa a revision", "solicitado", "en_revision", true},
		{"revision pasa a activo", "en_revision", "activo", true},
		{"activo pasa a finalizado", "activo", "finalizado", true},
		{"solicitado no salta revision", "solicitado", "activo", false},
		{"finalizado es un estado final", "finalizado", "activo", false},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if resultado := puedePasar(caso.de, caso.a); resultado != caso.quiere {
				t.Fatalf("puedePasar(%q, %q) = %v; se esperaba %v", caso.de, caso.a, resultado, caso.quiere)
			}
		})
	}
}
