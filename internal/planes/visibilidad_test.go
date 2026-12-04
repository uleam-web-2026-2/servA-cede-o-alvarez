package planes

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

func planesDeDosClientes() *repoFalso {
	return nuevoRepoFalso(
		Plan{ID: 1, Nombre: "Plan de cliente_demo", CaloriasDiarias: 1600, Estado: "solicitado", Dueno: "cliente_demo"},
		Plan{ID: 2, Nombre: "Plan de cliente_dos_demo", CaloriasDiarias: 1800, Estado: "solicitado", Dueno: "cliente_dos_demo"},
	)
}

func pedirCon(t *testing.T, r http.Handler, tokens *sesion.Tokens, u sesion.Usuario, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	t.Helper()
	token, err := tokens.Emitir(u)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

var (
	clienteDemo       = sesion.Usuario{ID: 1, Nombre: "cliente_demo", Rol: sesion.RolCliente}
	nutricionistaDemo = sesion.Usuario{ID: 2, Nombre: "nutricionista_demo", Rol: sesion.RolNutricionista}
)

func TestClienteSoloListaSusPlanes(t *testing.T) {
	s := NuevoServicio(planesDeDosClientes())

	propios, err := s.ListarPara(Visor{Cuenta: "cliente_demo"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(propios) != 1 || propios[0].ID != 1 {
		t.Fatalf("el cliente vio %+v; se esperaba solo el plan 1", propios)
	}

	todos, err := s.ListarPara(Visor{VeTodo: true}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(todos) != 2 {
		t.Fatalf("el nutricionista vio %d planes; se esperaban 2", len(todos))
	}
}

func TestClienteNoVeUnPlanAjeno(t *testing.T) {
	s := NuevoServicio(planesDeDosClientes())

	if _, err := s.BuscarPara(Visor{Cuenta: "cliente_demo"}, 2); !errors.Is(err, ErrNoExiste) {
		t.Fatalf("error=%v; un plan ajeno debe responder como inexistente", err)
	}
	if _, err := s.BuscarPara(Visor{Cuenta: "cliente_demo"}, 1); err != nil {
		t.Fatalf("el cliente no pudo ver su propio plan: %v", err)
	}
}

func TestRutasDePlanesNoMuestranPlanesAjenos(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-solo-para-pruebas")
	r := chi.NewRouter()
	NuevoManejador(NuevoServicio(planesDeDosClientes())).Rutas(r, tokens)

	if rec := pedirCon(t, r, tokens, clienteDemo, http.MethodGet, "/planes/2", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("GET /planes/2 de otro cliente respondió %d; se esperaba 404", rec.Code)
	}

	rec := pedirCon(t, r, tokens, clienteDemo, http.MethodGet, "/planes", "")
	var cuerpo struct {
		Datos []PlanRespuesta `json:"datos"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cuerpo); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || len(cuerpo.Datos) != 1 || cuerpo.Datos[0].Dueno != "cliente_demo" {
		t.Fatalf("GET /planes como cliente respondió %d con %+v", rec.Code, cuerpo.Datos)
	}

	if rec := pedirCon(t, r, tokens, nutricionistaDemo, http.MethodGet, "/planes/2", ""); rec.Code != http.StatusOK {
		t.Fatalf("el nutricionista no pudo ver el plan 2: %d", rec.Code)
	}
}

func TestClienteSolicitaPlanSinClienteID(t *testing.T) {
	repo := nuevoRepoFalso()
	tokens := sesion.NuevosTokens("secreto-solo-para-pruebas")
	r := chi.NewRouter()
	NuevoManejador(NuevoServicio(repo)).Rutas(r, tokens)

	rec := pedirCon(t, r, tokens, clienteDemo, http.MethodPost, "/planes", `{"Nombre":"Plan semanal","CaloriasDiarias":1600}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201 y llegó %d: %s", rec.Code, rec.Body.String())
	}
	plan, err := repo.Buscar(1)
	if err != nil {
		t.Fatal(err)
	}
	if plan.ClienteID != nil || plan.Dueno != "cliente_demo" {
		t.Fatalf("plan=%+v; se esperaba sin ficha histórica y con dueño cliente_demo", plan)
	}
}

func TestNutricionistaIndicaUnaFichaExistente(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-solo-para-pruebas")
	r := chi.NewRouter()
	NuevoManejador(NuevoServicio(nuevoRepoFalso())).Rutas(r, tokens)

	rec := pedirCon(t, r, tokens, nutricionistaDemo, http.MethodPost, "/planes", `{"Nombre":"Plan semanal","CaloriasDiarias":1600}`)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "cliente_no_existe") {
		t.Fatalf("se esperaba 422 cliente_no_existe y llegó %d: %s", rec.Code, rec.Body.String())
	}
}

func TestClientesSoloParaNutricionista(t *testing.T) {
	r, tokens := routerProtegidoParaPruebas()
	rec := solicitarConRol(t, r, tokens, sesion.RolCliente, http.MethodGet, "/clientes")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("GET /clientes como cliente respondió %d; se esperaba 403", rec.Code)
	}
}

func TestNutricionistaCreaPlanParaUnCliente(t *testing.T) {
	repo := nuevoRepoFalso()
	avisos := &avisadorFalso{}
	servicio := NuevoServicio(repo)
	servicio.AvisarCon(avisos)
	tokens := sesion.NuevosTokens("secreto-solo-para-pruebas")
	r := chi.NewRouter()
	NuevoManejador(servicio).Rutas(r, tokens)

	rec := pedirCon(t, r, tokens, nutricionistaDemo, http.MethodPost, "/planes", `{"UsuarioClienteID":2,"Nombre":"Plan semanal","CaloriasDiarias":1600}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201 y llegó %d: %s", rec.Code, rec.Body.String())
	}
	plan, err := repo.Buscar(1)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Dueno != "cliente_dos_demo" || plan.UsuarioClienteID == nil || *plan.UsuarioClienteID != 2 {
		t.Fatalf("plan=%+v; el dueño debe ser el cliente elegido, no el nutricionista", plan)
	}
	// El aviso de plan nuevo excluye a quien lo registró, no al cliente.
	if len(avisos.administracion) != 1 || avisos.administracion[0].quien != "nutricionista_demo" {
		t.Fatalf("avisos=%+v; se esperaba excluir a nutricionista_demo", avisos.administracion)
	}
}

func TestNutricionistaNoAsignaUnPlanAOtroNutricionista(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-solo-para-pruebas")
	r := chi.NewRouter()
	NuevoManejador(NuevoServicio(nuevoRepoFalso())).Rutas(r, tokens)

	rec := pedirCon(t, r, tokens, nutricionistaDemo, http.MethodPost, "/planes", `{"UsuarioClienteID":3,"Nombre":"Plan semanal","CaloriasDiarias":1600}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("se esperaba 422 y llegó %d: %s", rec.Code, rec.Body.String())
	}
}
