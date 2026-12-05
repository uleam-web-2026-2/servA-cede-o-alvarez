package herramientas

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/planes"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

// planesEnMemoria: un plan de cliente_demo y uno de cliente_dos_demo. Las
// pruebas del servidor MCP no necesitan base: prueban la puerta, no el almacén.
type planesEnMemoria struct{ planes map[uint]planes.Plan }

func (r *planesEnMemoria) Crear(p *planes.Plan) error {
	p.ID = uint(len(r.planes) + 1)
	r.planes[p.ID] = *p
	return nil
}
func (r *planesEnMemoria) PerfilIDPorCuenta(cuenta string) (uint, error) {
	switch cuenta {
	case "cliente_demo":
		return 1, nil
	case "cliente_dos_demo":
		return 2, nil
	}
	return 3, nil
}
func (r *planesEnMemoria) PerfilPorID(id uint) (planes.Perfil, error) {
	perfiles := map[uint]planes.Perfil{
		1: {ID: 1, Cuenta: "cliente_demo", Rol: sesion.RolCliente},
		2: {ID: 2, Cuenta: "cliente_dos_demo", Rol: sesion.RolCliente},
		3: {ID: 3, Cuenta: "nutricionista_demo", Rol: sesion.RolNutricionista},
	}
	p, ok := perfiles[id]
	if !ok {
		return planes.Perfil{}, planes.ErrSinPerfil
	}
	return p, nil
}
func (r *planesEnMemoria) ClienteExiste(uint) bool                   { return true }
func (r *planesEnMemoria) ListarClientes() ([]planes.Cliente, error) { return nil, nil }
func (r *planesEnMemoria) Borrar(uint) (int64, error)                { return 1, nil }
func (r *planesEnMemoria) Guardar(p *planes.Plan) error              { r.planes[p.ID] = *p; return nil }
func (r *planesEnMemoria) Listar(estado string) ([]planes.Plan, error) {
	var lista []planes.Plan
	for id := uint(1); id <= uint(len(r.planes)); id++ {
		if p := r.planes[id]; estado == "" || p.Estado == estado {
			lista = append(lista, p)
		}
	}
	return lista, nil
}
func (r *planesEnMemoria) Buscar(id uint) (planes.Plan, error) {
	p, ok := r.planes[id]
	if !ok {
		return planes.Plan{}, planes.ErrNoExiste
	}
	return p, nil
}

var tokensDePrueba = sesion.NuevosTokens("secreto-de-las-pruebas-mcp")

func servidorMCP(t *testing.T) (string, *planesEnMemoria) {
	t.Helper()
	repo := &planesEnMemoria{planes: map[uint]planes.Plan{
		1: {ID: 1, Nombre: "Plan de cliente_demo", CaloriasDiarias: 1600, Estado: "solicitado", Dueno: "cliente_demo"},
		2: {ID: 2, Nombre: "Plan de cliente_dos_demo", CaloriasDiarias: 1800, Estado: "solicitado", Dueno: "cliente_dos_demo"},
	}}
	srv := httptest.NewServer(Manejador(Nuevo(planes.NuevoServicio(repo)), tokensDePrueba))
	t.Cleanup(srv.Close)
	return srv.URL + "/mcp", repo
}

func token(t *testing.T, nombre, rol string) string {
	t.Helper()
	tk, err := tokensDePrueba.Emitir(sesion.Usuario{ID: 1, Nombre: nombre, Rol: rol})
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

// conBearer agrega la cabecera a cada petición, como el programa del hito.
type conBearer struct{ token string }

func (c conBearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+c.token)
	return http.DefaultTransport.RoundTrip(r)
}

// conectar abre una sesión con el cliente del SDK oficial. Con bearer, el
// token va en la cabecera; si no, en la dirección (?token=).
func conectar(t *testing.T, url, tk string, bearer bool) (*mcp.ClientSession, error) {
	t.Helper()
	transporte := &mcp.StreamableClientTransport{Endpoint: url, MaxRetries: -1}
	if bearer {
		transporte.HTTPClient = &http.Client{Transport: conBearer{tk}}
	} else if tk != "" {
		transporte.Endpoint += "?token=" + tk
	}
	cliente := mcp.NewClient(&mcp.Implementation{Name: "pruebas", Version: "1"}, nil)
	s, err := cliente.Connect(context.Background(), transporte, nil)
	if err == nil {
		t.Cleanup(func() { _ = s.Close() })
	}
	return s, err
}

func llamar(t *testing.T, s *mcp.ClientSession, nombre string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: nombre, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func texto(r *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range r.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

func TestListaLasHerramientasConDescripcionYParametros(t *testing.T) {
	url, _ := servidorMCP(t)
	s, err := conectar(t, url, token(t, "cliente_demo", sesion.RolCliente), true)
	if err != nil {
		t.Fatal(err)
	}
	lista, err := s.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(lista.Tools) < 3 {
		t.Fatalf("hay %d herramientas", len(lista.Tools))
	}
	for _, h := range lista.Tools {
		esquema, _ := json.Marshal(h.InputSchema)
		if h.Description == "" || !strings.Contains(string(esquema), `"properties"`) {
			t.Errorf("%s: sin descripción o sin parámetros: %s", h.Name, esquema)
		}
	}
}

func TestCadaClienteVeSoloLoSuyo(t *testing.T) {
	url, _ := servidorMCP(t)
	for _, bearer := range []bool{true, false} { // con la cabecera y con ?token=
		s, err := conectar(t, url, token(t, "cliente_dos_demo", sesion.RolCliente), bearer)
		if err != nil {
			t.Fatalf("bearer=%v: %v", bearer, err)
		}
		res := llamar(t, s, "mis_planes", map[string]any{})
		if res.IsError || !strings.Contains(texto(res), `"cliente":"cliente_dos_demo"`) || strings.Contains(texto(res), `"cliente":"cliente_demo"`) {
			t.Fatalf("bearer=%v, cliente_dos_demo ve: %s", bearer, texto(res))
		}
		if res := llamar(t, s, "ver_plan", map[string]any{"id": 1}); !res.IsError || !strings.HasPrefix(texto(res), "404") {
			t.Fatalf("bearer=%v, abrió el plan de otro cliente: %s", bearer, texto(res))
		}
	}
}

func TestSinTokenSeRechaza(t *testing.T) {
	url, _ := servidorMCP(t)
	if _, err := conectar(t, url, "", false); err == nil {
		t.Fatal("sin token se conectó")
	}
	if _, err := conectar(t, url, "token-inventado", true); err == nil {
		t.Fatal("con un token inventado se conectó")
	}
}

func TestElClienteSolicitaUnPlanASuNombre(t *testing.T) {
	url, repo := servidorMCP(t)
	s, err := conectar(t, url, token(t, "cliente_demo", sesion.RolCliente), true)
	if err != nil {
		t.Fatal(err)
	}
	res := llamar(t, s, "solicitar_plan", map[string]any{"nombre": "Plan semanal", "calorias_diarias": 1700, "usuario_cliente_id": 2})
	if res.IsError || repo.planes[3].Dueno != "cliente_demo" || repo.planes[3].Estado != "solicitado" {
		t.Fatalf("%s · plan=%+v; el cliente solo crea planes para sí mismo", texto(res), repo.planes[3])
	}
	if res := llamar(t, s, "solicitar_plan", map[string]any{"nombre": "Plan", "calorias_diarias": 500}); !res.IsError || !strings.HasPrefix(texto(res), "422") {
		t.Fatalf("calorías fuera de rango: %s", texto(res))
	}
}

func TestLaIANoPuedeMasQueLaPersona(t *testing.T) {
	url, repo := servidorMCP(t)
	cliente, err := conectar(t, url, token(t, "cliente_demo", sesion.RolCliente), true)
	if err != nil {
		t.Fatal(err)
	}
	res := llamar(t, cliente, "cambiar_estado", map[string]any{"id": 1, "estado": "en_revision"})
	if !res.IsError || !strings.HasPrefix(texto(res), "403") || repo.planes[1].Estado != "solicitado" {
		t.Fatalf("cliente: %s · el plan quedó %s", texto(res), repo.planes[1].Estado)
	}
	nutricionista, err := conectar(t, url, token(t, "nutricionista_demo", sesion.RolNutricionista), false)
	if err != nil {
		t.Fatal(err)
	}
	if res := llamar(t, nutricionista, "cambiar_estado", map[string]any{"id": 1, "estado": "en_revision"}); res.IsError {
		t.Fatalf("nutricionista: %s", texto(res))
	}
	// La misma máquina de estados de la API: de en_revision no se salta a finalizado.
	if res := llamar(t, nutricionista, "cambiar_estado", map[string]any{"id": 1, "estado": "finalizado"}); !res.IsError || !strings.HasPrefix(texto(res), "422") {
		t.Fatalf("nutricionista, transición prohibida: %s", texto(res))
	}
	// Y pagada solo llega con un pago aprobado.
	repo.planes[2] = planes.Plan{ID: 2, Nombre: "Plan activo", CaloriasDiarias: 1800, Estado: "activo", Dueno: "cliente_dos_demo"}
	if res := llamar(t, nutricionista, "cambiar_estado", map[string]any{"id": 2, "estado": "pagada"}); !res.IsError || !strings.HasPrefix(texto(res), "422") {
		t.Fatalf("pagada a mano: %s", texto(res))
	}
}
