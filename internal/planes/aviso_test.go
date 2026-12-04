package planes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

// avisadorFalso anota a quién se avisó, sin WebSocket.
type avisadorFalso struct {
	enviados       []avisoAnotado
	administracion []avisoAnotado // quien = excepto
}

type avisoAnotado struct {
	quien string
	aviso Aviso
}

func (a *avisadorFalso) Enviar(quien string, av Aviso) {
	a.enviados = append(a.enviados, avisoAnotado{quien: quien, aviso: av})
}

func (a *avisadorFalso) AvisarAdministracion(av Aviso, excepto string) {
	a.administracion = append(a.administracion, avisoAnotado{quien: excepto, aviso: av})
}

func TestCambiarEstadoAvisaAlDueno(t *testing.T) {
	repo := nuevoRepoFalso(Plan{ID: 7, ClienteID: 1, Nombre: "Plan de prueba", CaloriasDiarias: 1600, Estado: "solicitado", Dueno: "cliente_demo"})
	avisos := &avisadorFalso{}
	servicio := NuevoServicio(repo)
	servicio.AvisarCon(avisos)

	if _, err := servicio.CambiarEstado(7, "en_revision"); err != nil {
		t.Fatalf("CambiarEstado devolvió error: %v", err)
	}

	if len(avisos.enviados) != 1 {
		t.Fatalf("se esperaba 1 aviso y hubo %d", len(avisos.enviados))
	}
	got := avisos.enviados[0]
	if got.quien != "cliente_demo" {
		t.Fatalf("el aviso fue para %q; se esperaba cliente_demo", got.quien)
	}
	if got.aviso.Tipo != "estado_cambiado" || got.aviso.ID != 7 || got.aviso.Estado != "en_revision" {
		t.Fatalf("aviso inesperado: %+v", got.aviso)
	}
}

func TestCambiarEstadoAsignaNutricionista(t *testing.T) {
	repo := nuevoRepoFalso(Plan{ID: 12, ClienteID: 1, Estado: "solicitado", Dueno: "cliente_demo"})
	servicio := NuevoServicio(repo)

	plan, err := servicio.CambiarEstadoComo(12, "en_revision", "nutricionista_demo")
	if err != nil {
		t.Fatal(err)
	}
	if plan.NutricionistaID == nil || *plan.NutricionistaID != 3 {
		t.Fatalf("nutricionista=%v; se esperaba el perfil 3", plan.NutricionistaID)
	}
}

func TestTransicionProhibidaNoAvisa(t *testing.T) {
	repo := nuevoRepoFalso(Plan{ID: 8, ClienteID: 1, Estado: "solicitado", Dueno: "cliente_demo"})
	avisos := &avisadorFalso{}
	servicio := NuevoServicio(repo)
	servicio.AvisarCon(avisos)

	// De solicitado no se puede saltar a activo sin pasar por en_revision.
	if _, err := servicio.CambiarEstado(8, "activo"); err == nil {
		t.Fatal("se esperaba un error por transición prohibida")
	}
	if len(avisos.enviados) != 0 {
		t.Fatalf("no debía avisar a nadie y avisó %d veces", len(avisos.enviados))
	}
}

func TestGuardarFallidoNoAvisa(t *testing.T) {
	repo := nuevoRepoFalso(Plan{ID: 9, ClienteID: 1, Estado: "solicitado", Dueno: "cliente_demo"})
	repo.errGuardar = errBaseCaida
	avisos := &avisadorFalso{}
	servicio := NuevoServicio(repo)
	servicio.AvisarCon(avisos)

	if _, err := servicio.CambiarEstado(9, "en_revision"); err == nil {
		t.Fatal("se esperaba el error de Guardar")
	}
	if len(avisos.enviados) != 0 {
		t.Fatalf("el estado no se guardó y aun así avisó %d veces", len(avisos.enviados))
	}
}

func TestCrearPlanTomaElDuenoDelToken(t *testing.T) {
	repo := nuevoRepoFalso()
	tokens := sesion.NuevosTokens("secreto-solo-para-pruebas")
	r := chi.NewRouter()
	NuevoManejador(NuevoServicio(repo)).Rutas(r, tokens)

	token, err := tokens.Emitir(sesion.Usuario{ID: 1, Nombre: "cliente_demo", Rol: sesion.RolCliente})
	if err != nil {
		t.Fatal(err)
	}
	// El cuerpo intenta poner a otra persona como dueña: se ignora.
	cuerpo := `{"ClienteID":1,"Nombre":"Plan semanal","CaloriasDiarias":1600,"Dueno":"cliente_dos_demo"}`
	req := httptest.NewRequest(http.MethodPost, "/planes", strings.NewReader(cuerpo))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201 y llegó %d: %s", rec.Code, rec.Body.String())
	}
	plan, err := repo.Buscar(1)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Dueno != "cliente_demo" {
		t.Fatalf("el plan quedó a nombre de %q; se esperaba cliente_demo (el del token)", plan.Dueno)
	}
	if plan.UsuarioClienteID == nil || *plan.UsuarioClienteID != 1 {
		t.Fatalf("el plan no quedó vinculado al perfil del cliente: %v", plan.UsuarioClienteID)
	}
}

func TestRetoCrearPlanAvisaALaAdministracion(t *testing.T) {
	repo := nuevoRepoFalso()
	avisos := &avisadorFalso{}
	servicio := NuevoServicio(repo)
	servicio.AvisarCon(avisos)

	plan := Plan{ClienteID: 1, Nombre: "Plan nuevo", CaloriasDiarias: 1600, Dueno: "cliente_demo"}
	if err := servicio.Crear(&plan); err != nil {
		t.Fatal(err)
	}
	if len(avisos.administracion) != 1 || len(avisos.enviados) != 0 {
		t.Fatalf("se esperaba 1 aviso a la administración y ninguno personal; hubo %d y %d",
			len(avisos.administracion), len(avisos.enviados))
	}
	got := avisos.administracion[0]
	if got.aviso.Tipo != "plan_nuevo" || got.aviso.ID != plan.ID {
		t.Fatalf("aviso inesperado: %+v", got.aviso)
	}
	if got.quien != "cliente_demo" {
		t.Fatalf("quien creó el plan debe quedar excluido; excepto=%q", got.quien)
	}
}
