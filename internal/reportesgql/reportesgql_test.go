package reportesgql

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/reportes"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

// reportesEnMemoria responde como el almacén, sin base de datos.
type reportesEnMemoria struct{}

func uno() *uint { v := uint(1); return &v }

func (reportesEnMemoria) ContarPlanesPorEstado(context.Context) ([]reportes.EstadoCantidad, error) {
	return []reportes.EstadoCantidad{{Estado: "activo", Cantidad: 2}, {Estado: "solicitado", Cantidad: 1}}, nil
}
func (reportesEnMemoria) PlanesConEstado(_ context.Context, estado string) ([]reportes.PlanResumen, error) {
	if estado != "activo" {
		return nil, nil
	}
	return []reportes.PlanResumen{
		{ID: 7, Nombre: "Plan semanal", CaloriasDiarias: 1600, Estado: "activo", Creado: time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC), UsuarioClienteID: uno()},
		{ID: 8, Nombre: "Plan sin perfil", CaloriasDiarias: 1800, Estado: "activo"},
	}, nil
}
func (r reportesEnMemoria) PlanesDeCliente(ctx context.Context, _ uint) ([]reportes.PlanResumen, error) {
	return r.PlanesConEstado(ctx, "activo")
}
func (reportesEnMemoria) Cliente(_ context.Context, id uint) (reportes.Cliente, error) {
	return reportes.Cliente{ID: id, Nombre: "Cliente Demo", Correo: "cliente.demo@example.com"}, nil
}
func (reportesEnMemoria) AlimentosMasConsumidos(_ context.Context, limite int) ([]reportes.AlimentoConsumido, error) {
	todos := []reportes.AlimentoConsumido{
		{AlimentoID: 2, Nombre: "Banano", Veces: 5, GramosTotales: 600, Clientes: 2},
		{AlimentoID: 1, Nombre: "Avena", Veces: 3, GramosTotales: 120, Clientes: 1},
	}
	if limite < len(todos) {
		todos = todos[:limite]
	}
	return todos, nil
}
func (reportesEnMemoria) EmbudoPorOrigen(context.Context) ([]reportes.OrigenEmbudo, error) {
	return []reportes.OrigenEmbudo{{Origen: "tiktok", Registrados: 4, PagaronConCupon: 1}}, nil
}

var tokensDePrueba = sesion.NuevosTokens("secreto-de-las-pruebas-graphql")

func servidor(t *testing.T) string {
	t.Helper()
	r := chi.NewRouter()
	Rutas(r, tokensDePrueba, reportes.NuevoServicio(reportesEnMemoria{}))
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv.URL + "/graphql"
}

func consultar(t *testing.T, url, rol, consulta string) (int, map[string]any) {
	t.Helper()
	cuerpo, _ := json.Marshal(map[string]string{"query": consulta})
	peticion, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(string(cuerpo)))
	peticion.Header.Set("Content-Type", "application/json")
	if rol != "" {
		token, err := tokensDePrueba.Emitir(sesion.Usuario{ID: 3, Nombre: rol + "_demo", Rol: rol})
		if err != nil {
			t.Fatal(err)
		}
		peticion.Header.Set("Authorization", "Bearer "+token)
	}
	respuesta, err := http.DefaultClient.Do(peticion)
	if err != nil {
		t.Fatal(err)
	}
	defer respuesta.Body.Close()
	var salida map[string]any
	_ = json.NewDecoder(respuesta.Body).Decode(&salida)
	return respuesta.StatusCode, salida
}

// Las dos consultas que usa la pantalla de reportes (las mismas de la hoja).
const (
	consultaPlanesPorEstado = `query PlanesPorEstado { planesPorEstado { estado cantidad } }`
	consultaAlimentos       = `query AlimentosMasConsumidos { alimentosMasConsumidos(limite: 1) { alimento { id nombre } veces gramosTotales clientes } }`
	// Anidada a propósito: profundidad 8, más que el límite de 6.
	consultaDemasiadoProfunda = `{ planesPorEstado { planes { cliente { planes { cliente { planes { cliente { nombre } } } } } } } }`
)

func TestLosReportesRespondenAlNutricionista(t *testing.T) {
	url := servidor(t)
	codigo, salida := consultar(t, url, sesion.RolNutricionista, consultaPlanesPorEstado)
	if codigo != http.StatusOK || salida["errors"] != nil {
		t.Fatalf("código=%d salida=%v", codigo, salida)
	}
	estados := salida["data"].(map[string]any)["planesPorEstado"].([]any)
	if len(estados) != len(reportes.EstadosPlan) {
		t.Fatalf("estados=%v; se esperaban los cinco, también los que tienen cero", estados)
	}
	if primero := estados[0].(map[string]any); primero["estado"] != "solicitado" || primero["cantidad"] != float64(1) {
		t.Fatalf("primero=%v", primero)
	}

	codigo, salida = consultar(t, url, sesion.RolNutricionista, consultaAlimentos)
	if codigo != http.StatusOK || salida["errors"] != nil {
		t.Fatalf("código=%d salida=%v", codigo, salida)
	}
	alimentos := salida["data"].(map[string]any)["alimentosMasConsumidos"].([]any)
	if len(alimentos) != 1 || alimentos[0].(map[string]any)["alimento"].(map[string]any)["nombre"] != "Banano" {
		t.Fatalf("alimentos=%v", alimentos)
	}
}

func TestSinTokenOConOtroRolSeRechaza(t *testing.T) {
	url := servidor(t)
	if codigo, _ := consultar(t, url, "", consultaPlanesPorEstado); codigo != http.StatusUnauthorized {
		t.Fatalf("sin token: código=%d", codigo)
	}
	if codigo, salida := consultar(t, url, sesion.RolCliente, consultaPlanesPorEstado); codigo != http.StatusForbidden || salida["data"] != nil {
		t.Fatalf("cliente: código=%d salida=%v", codigo, salida)
	}
}

func TestUnaConsultaDemasiadoProfundaSeRechaza(t *testing.T) {
	codigo, salida := consultar(t, servidor(t), sesion.RolNutricionista, consultaDemasiadoProfunda)
	if salida["errors"] == nil || salida["data"] != nil {
		t.Fatalf("código=%d salida=%v; se esperaba errors y sin datos", codigo, salida)
	}
}

func TestDentroDelLimiteSePuedeAnidar(t *testing.T) {
	consulta := `{ planesPorEstado { estado planes { nombre cliente { nombre correo } } } }`
	_, salida := consultar(t, servidor(t), sesion.RolNutricionista, consulta)
	if salida["errors"] != nil || !strings.Contains(mustJSON(salida), `"correo":"cliente.demo@example.com"`) {
		t.Fatalf("salida=%v", salida)
	}
}

func TestElServicioTambienExigeElRol(t *testing.T) {
	s := reportes.NuevoServicio(reportesEnMemoria{})
	ctx := sesion.ConSesion(context.Background(), sesion.Sesion{Nombre: "cliente_demo", Rol: sesion.RolCliente})
	if _, err := s.PlanesPorEstado(ctx, quien(ctx)); err == nil {
		t.Fatal("un cliente no debe ver los reportes aunque llegue por otra puerta")
	}
}

func TestElEsquemaEsElMismoQueElDeDocs(t *testing.T) {
	docs, err := os.ReadFile("../../docs/esquema.graphql")
	if err != nil {
		t.Fatal(err)
	}
	normalizar := func(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }
	if normalizar(string(docs)) != normalizar(Esquema) {
		t.Fatal("docs/esquema.graphql e internal/reportesgql/esquema.graphql no son iguales")
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
