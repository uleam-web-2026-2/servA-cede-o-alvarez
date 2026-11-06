package planes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

type resultadoErrorPrueba struct {
	OK    bool `json:"ok"`
	Error struct {
		Codigo string `json:"codigo"`
	} `json:"error"`
}

func solicitarManejador(t *testing.T, metodo, ruta, cuerpo string) (int, resultadoErrorPrueba) {
	t.Helper()

	r := chi.NewRouter()
	(&Manejador{}).Rutas(r)
	req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	var resultado resultadoErrorPrueba
	if err := json.Unmarshal(rec.Body.Bytes(), &resultado); err != nil {
		t.Fatalf("decodificar respuesta %q: %v", rec.Body.String(), err)
	}
	return rec.Code, resultado
}

func TestManejadorCrearRechazaJSONInvalido(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{nombre: "JSON malformado", cuerpo: `{"Nombre":`},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			estado, resultado := solicitarManejador(t, http.MethodPost, "/planes", caso.cuerpo)
			if estado != http.StatusBadRequest || resultado.Error.Codigo != "json_invalido" {
				t.Fatalf("estado HTTP=%d, codigo=%q; se esperaba 400 json_invalido", estado, resultado.Error.Codigo)
			}
		})
	}
}

func TestManejadorCrearRechazaDatosInvalidos(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
	}{
		{nombre: "nombre vacio", cuerpo: `{"ClienteID":1,"Nombre":" ","CaloriasDiarias":1600,"Estado":"activo"}`},
		{nombre: "calorias bajo minimo", cuerpo: `{"ClienteID":1,"Nombre":"Plan","CaloriasDiarias":1199,"Estado":"activo"}`},
		{nombre: "calorias sobre maximo", cuerpo: `{"ClienteID":1,"Nombre":"Plan","CaloriasDiarias":3001,"Estado":"activo"}`},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			estado, resultado := solicitarManejador(t, http.MethodPost, "/planes", caso.cuerpo)
			if estado != http.StatusUnprocessableEntity || resultado.Error.Codigo != "datos_invalidos" {
				t.Fatalf("estado HTTP=%d, codigo=%q; se esperaba 422 datos_invalidos", estado, resultado.Error.Codigo)
			}
		})
	}
}

func TestCrearPlanDTOIgnoraIDYEstadoEnviadosPorCliente(t *testing.T) {
	var entrada CrearPlanPeticion
	if err := json.Unmarshal([]byte(`{"ID":77,"ClienteID":1,"Nombre":"Plan","CaloriasDiarias":1600,"Estado":"finalizado"}`), &entrada); err != nil {
		t.Fatal(err)
	}
	plan := entrada.aEntidad()
	if plan.ID != 0 || plan.Estado != "" {
		t.Fatalf("el DTO permitió controlar ID=%d Estado=%q", plan.ID, plan.Estado)
	}
}

func TestActualizarPlanDTOIgnoraEstadoEnviadoPorCliente(t *testing.T) {
	var entrada ActualizarPlanPeticion
	if err := json.Unmarshal([]byte(`{"Nombre":"Plan actualizado","CaloriasDiarias":1700,"Estado":"finalizado"}`), &entrada); err != nil {
		t.Fatal(err)
	}
	plan := entrada.aEntidad()
	if plan.Estado != "" {
		t.Fatalf("el DTO permitió controlar Estado=%q", plan.Estado)
	}
}

func TestManejadorListarRechazaEstadoInvalido(t *testing.T) {
	estado, resultado := solicitarManejador(t, http.MethodGet, "/planes?estado=pausado", "")
	if estado != http.StatusUnprocessableEntity || resultado.Error.Codigo != "estado_invalido" {
		t.Fatalf("estado HTTP=%d, codigo=%q; se esperaba 422 estado_invalido", estado, resultado.Error.Codigo)
	}
}

func TestManejadoresRechazanIDInvalido(t *testing.T) {
	for _, ruta := range []string{"/planes/0", "/planes/abc", "/planes/-1"} {
		t.Run(ruta, func(t *testing.T) {
			estado, resultado := solicitarManejador(t, http.MethodGet, ruta, "")
			if estado != http.StatusBadRequest || resultado.Error.Codigo != "id_invalido" {
				t.Fatalf("estado HTTP=%d, codigo=%q; se esperaba 400 id_invalido", estado, resultado.Error.Codigo)
			}
		})
	}
}

func TestManejadorActualizarRechazaCuerpoInvalido(t *testing.T) {
	estado, resultado := solicitarManejador(t, http.MethodPut, "/planes/1", `{mal json`)
	if estado != http.StatusBadRequest || resultado.Error.Codigo != "json_invalido" {
		t.Fatalf("estado HTTP=%d, codigo=%q; se esperaba 400 json_invalido", estado, resultado.Error.Codigo)
	}
}
