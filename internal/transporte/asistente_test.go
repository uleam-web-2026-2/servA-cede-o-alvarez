package transporte

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/asistente"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

type modeloDePrueba struct{ tarda time.Duration }

func (m modeloDePrueba) Completar(ctx context.Context, _, _ string) (string, error) {
	select {
	case <-time.After(m.tarda):
		return `{"entendido": true, "consumos": [{"alimento_id": 2, "cantidad_g": 120}]}`, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func catalogoDePrueba() ([]asistente.Alimento, error) {
	return []asistente.Alimento{{ID: 2, Nombre: "Banano", PorcionBaseG: 100}}, nil
}

func servidorAsistente(t *testing.T, modelo asistente.Modelo, espera time.Duration, limite int) (string, *sesion.Tokens) {
	t.Helper()
	tokens := sesion.NuevosTokens("secreto-solo-para-pruebas")
	r := chi.NewRouter()
	(&Asistente{Asistente: asistente.Nuevo(modelo, catalogoDePrueba, espera), Limite: limite}).Rutas(r, tokens)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv.URL + "/consumos/interpretar", tokens
}

func pedirSugerencia(t *testing.T, direccion, token, texto string) (int, map[string]any) {
	t.Helper()
	peticion, _ := http.NewRequest(http.MethodPost, direccion, strings.NewReader(`{"texto": "`+texto+`"}`))
	peticion.Header.Set("Content-Type", "application/json")
	if token != "" {
		peticion.Header.Set("Authorization", "Bearer "+token)
	}
	respuesta, err := http.DefaultClient.Do(peticion)
	if err != nil {
		t.Fatal(err)
	}
	defer respuesta.Body.Close()
	var cuerpo map[string]any
	_ = json.NewDecoder(respuesta.Body).Decode(&cuerpo)
	return respuesta.StatusCode, cuerpo
}

func TestElAsistenteDevuelveLaSugerencia(t *testing.T) {
	direccion, tokens := servidorAsistente(t, modeloDePrueba{}, time.Second, 10)
	codigo, cuerpo := pedirSugerencia(t, direccion, tokenDe(t, tokens, 1, "cliente_demo", sesion.RolCliente), "un banano")
	if codigo != http.StatusOK || cuerpo["ok"] != true {
		t.Fatalf("código=%d cuerpo=%v", codigo, cuerpo)
	}
}

func TestPasadoElLimiteResponde429SoloAEsaPersona(t *testing.T) {
	direccion, tokens := servidorAsistente(t, modeloDePrueba{}, time.Second, 3)
	cliente := tokenDe(t, tokens, 1, "cliente_demo", sesion.RolCliente)
	for i := 1; i <= 3; i++ {
		if codigo, _ := pedirSugerencia(t, direccion, cliente, "un banano"); codigo != http.StatusOK {
			t.Fatalf("llamada %d: código=%d", i, codigo)
		}
	}
	codigo, cuerpo := pedirSugerencia(t, direccion, cliente, "un banano")
	if codigo != http.StatusTooManyRequests {
		t.Fatalf("cuarta llamada: código=%d; se esperaba 429", codigo)
	}
	if detalle, _ := cuerpo["error"].(map[string]any); detalle["mensaje"] != MensajeLimiteSuperado {
		t.Fatalf("cuerpo=%v; se esperaba el mensaje para el usuario", cuerpo)
	}
	// Otra persona no comparte el límite.
	otra := tokenDe(t, tokens, 2, "cliente_dos_demo", sesion.RolCliente)
	if codigo, _ := pedirSugerencia(t, direccion, otra, "un banano"); codigo != http.StatusOK {
		t.Fatalf("otra persona: código=%d; el límite es por usuario", codigo)
	}
}

func TestSiElModeloTardaResponde503ATiempo(t *testing.T) {
	direccion, tokens := servidorAsistente(t, modeloDePrueba{tarda: 30 * time.Second}, 300*time.Millisecond, 10)
	inicio := time.Now()
	codigo, cuerpo := pedirSugerencia(t, direccion, tokenDe(t, tokens, 1, "cliente_demo", sesion.RolCliente), "un banano")
	if codigo != http.StatusServiceUnavailable {
		t.Fatalf("código=%d; se esperaba 503", codigo)
	}
	if transcurrido := time.Since(inicio); transcurrido > 2*time.Second {
		t.Fatalf("tardó %v; tenía que responder cerca de los 300 ms", transcurrido)
	}
	if detalle, _ := cuerpo["error"].(map[string]any); detalle["mensaje"] != MensajeNoDisponible {
		t.Fatalf("cuerpo=%v", cuerpo)
	}
}

func TestSinTokenResponde401YElNutricionista403(t *testing.T) {
	direccion, tokens := servidorAsistente(t, modeloDePrueba{}, time.Second, 10)
	if codigo, _ := pedirSugerencia(t, direccion, "", "un banano"); codigo != http.StatusUnauthorized {
		t.Fatalf("sin token: código=%d", codigo)
	}
	nutricionista := tokenDe(t, tokens, 3, "nutricionista_demo", sesion.RolNutricionista)
	if codigo, _ := pedirSugerencia(t, direccion, nutricionista, "un banano"); codigo != http.StatusForbidden {
		t.Fatalf("nutricionista: código=%d; solo el cliente registra consumos", codigo)
	}
}
