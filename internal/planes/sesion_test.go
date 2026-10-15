package planes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

func routerProtegidoParaPruebas() (*chi.Mux, *sesion.Tokens) {
	tokens := sesion.NuevosTokens("secreto-solo-para-pruebas")
	r := chi.NewRouter()
	(&Manejador{DB: nil}).Rutas(r, tokens)
	return r, tokens
}

func solicitarConRol(t *testing.T, r http.Handler, tokens *sesion.Tokens, rol string, metodo string, ruta string) *httptest.ResponseRecorder {
	t.Helper()
	token, err := tokens.Emitir(sesion.Usuario{ID: 1, Nombre: "prueba", Rol: rol})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(metodo, ruta, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestRutasProtegidasSinTokenResponden401(t *testing.T) {
	r, _ := routerProtegidoParaPruebas()

	for _, caso := range []struct {
		metodo string
		ruta   string
	}{
		{http.MethodGet, "/planes"},
		{http.MethodGet, "/planes/1"},
		{http.MethodPatch, "/planes/1"},
	} {
		t.Run(caso.metodo+" "+caso.ruta, func(t *testing.T) {
			req := httptest.NewRequest(caso.metodo, caso.ruta, nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("se esperaba 401 y llegó %d", rec.Code)
			}
		})
	}
}

func TestCambiarEstadoConClienteResponde403(t *testing.T) {
	r, tokens := routerProtegidoParaPruebas()
	rec := solicitarConRol(t, r, tokens, sesion.RolCliente, http.MethodPatch, "/planes/1")

	if rec.Code != http.StatusForbidden {
		t.Fatalf("se esperaba 403 y llegó %d", rec.Code)
	}
}
