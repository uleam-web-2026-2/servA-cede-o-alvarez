package reportesgql

// Cambio del cliente · Criterio 7: los reportes de GraphQL distinguen el medio de pago.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/reportes"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

type pagosEnMemoria struct{}

func (pagosEnMemoria) PagosPorMedio(context.Context) ([]reportes.PagosMedio, error) {
	return []reportes.PagosMedio{
		{Medio: "deuna", Aprobados: 2, Vencidos: 1, MontoCobrado: 6000},
		{Medio: "efectivo", Aprobados: 1, Anulados: 1, MontoCobrado: 3000},
	}, nil
}

func TestCriterio7_LosReportesDistinguenElMedioDePago(t *testing.T) {
	s := reportes.NuevoServicio(reportesEnMemoria{})
	s.ContarPagosCon(pagosEnMemoria{})
	r := chi.NewRouter()
	Rutas(r, tokensDePrueba, s)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)

	codigo, salida := consultar(t, srv.URL+"/graphql", sesion.RolNutricionista,
		`query PagosPorMedio { pagosPorMedio { medio aprobados porConfirmar vencidos anulados montoCobrado } }`)
	if codigo != http.StatusOK || salida["errors"] != nil {
		t.Fatalf("código=%d salida=%v", codigo, salida)
	}
	filas := salida["data"].(map[string]any)["pagosPorMedio"].([]any)
	if len(filas) != 3 {
		t.Fatalf("filas=%v; se esperaban tarjeta, efectivo y deuna, también los que no tienen pagos", filas)
	}
	medios := map[string]map[string]any{}
	for _, f := range filas {
		fila := f.(map[string]any)
		medios[fila["medio"].(string)] = fila
	}
	if medios["deuna"]["aprobados"] != float64(2) || medios["deuna"]["vencidos"] != float64(1) || medios["deuna"]["montoCobrado"] != float64(6000) {
		t.Fatalf("deuna=%v", medios["deuna"])
	}
	if medios["efectivo"]["anulados"] != float64(1) || medios["tarjeta"]["aprobados"] != float64(0) {
		t.Fatalf("efectivo=%v tarjeta=%v", medios["efectivo"], medios["tarjeta"])
	}

	// Como los demás reportes, solo para el nutricionista.
	if codigo, _ := consultar(t, srv.URL+"/graphql", sesion.RolCliente, `{ pagosPorMedio { medio } }`); codigo != http.StatusForbidden {
		t.Fatalf("cliente: código=%d", codigo)
	}
}
