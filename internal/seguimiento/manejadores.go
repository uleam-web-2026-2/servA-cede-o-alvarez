package seguimiento

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/respuesta"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

type Manejador struct{ Servicio *Servicio }

func NuevoManejador(s *Servicio) *Manejador { return &Manejador{Servicio: s} }

func (m *Manejador) Rutas(r chi.Router, tokens *sesion.Tokens) {
	a := r.With(tokens.Autenticar)
	a.Get("/usuarios", m.usuarios)
	a.Get("/objetivos", m.objetivos)
	a.Get("/alimentos", m.alimentos)
	a.Get("/planes-alimenticios", m.planes)
	a.Get("/planes-alimenticios/{id}/comidas", m.comidas)
	a.Get("/comidas/{id}/detalles", m.detalles)
	a.Get("/consumos", m.consumos)
	a.Post("/consumos", m.crearConsumo)
	a.Get("/actividades-fisicas", m.actividades)
	a.Post("/actividades-fisicas", m.crearActividad)
	a.Get("/registros-peso", m.pesos)
	a.Post("/registros-peso", m.crearPeso)
}

func sesionActual(r *http.Request) sesion.Sesion { v, _ := sesion.De(r); return v }
func idRuta(w http.ResponseWriter, r *http.Request) (uint, bool) {
	n, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || n <= 0 {
		respuesta.Error(w, http.StatusBadRequest, "id_invalido", "el id debe ser un número positivo")
		return 0, false
	}
	return uint(n), true
}
func jsonPeticion(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "el cuerpo no es un JSON válido")
		return false
	}
	return true
}
func responderError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrProhibido):
		respuesta.Error(w, http.StatusForbidden, "prohibido", err.Error())
	case errors.Is(err, ErrNoExiste):
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", err.Error())
	case errors.Is(err, ErrDatosInvalidos):
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_invalidos", err.Error())
	default:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo completar la operación")
	}
}
func listar[T any](w http.ResponseWriter, datos []T, err error) {
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, datos)
}

func (m *Manejador) usuarios(w http.ResponseWriter, r *http.Request) {
	v, err := m.Servicio.Usuarios(sesionActual(r))
	listar(w, v, err)
}
func (m *Manejador) objetivos(w http.ResponseWriter, r *http.Request) {
	v, err := m.Servicio.Objetivos(sesionActual(r))
	listar(w, v, err)
}
func (m *Manejador) alimentos(w http.ResponseWriter, _ *http.Request) {
	v, err := m.Servicio.Alimentos()
	listar(w, v, err)
}
func (m *Manejador) planes(w http.ResponseWriter, r *http.Request) {
	v, err := m.Servicio.Planes(sesionActual(r))
	listar(w, v, err)
}
func (m *Manejador) comidas(w http.ResponseWriter, r *http.Request) {
	id, ok := idRuta(w, r)
	if ok {
		v, err := m.Servicio.Comidas(sesionActual(r), id)
		listar(w, v, err)
	}
}
func (m *Manejador) detalles(w http.ResponseWriter, r *http.Request) {
	id, ok := idRuta(w, r)
	if ok {
		v, err := m.Servicio.Detalles(sesionActual(r), id)
		listar(w, v, err)
	}
}
func (m *Manejador) consumos(w http.ResponseWriter, r *http.Request) {
	v, err := m.Servicio.Consumos(sesionActual(r))
	listar(w, v, err)
}
func (m *Manejador) actividades(w http.ResponseWriter, r *http.Request) {
	v, err := m.Servicio.Actividades(sesionActual(r))
	listar(w, v, err)
}
func (m *Manejador) pesos(w http.ResponseWriter, r *http.Request) {
	v, err := m.Servicio.Pesos(sesionActual(r))
	listar(w, v, err)
}

func (m *Manejador) crearConsumo(w http.ResponseWriter, r *http.Request) {
	var p struct {
		AlimentoID uint      `json:"alimento_id"`
		CantidadG  float64   `json:"cantidad_g"`
		Registrado time.Time `json:"registrado"`
	}
	if !jsonPeticion(w, r, &p) {
		return
	}
	v, err := m.Servicio.CrearConsumo(sesionActual(r), p.AlimentoID, p.CantidadG, p.Registrado)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusCreated, v)
}
func (m *Manejador) crearActividad(w http.ResponseWriter, r *http.Request) {
	var p struct {
		Tipo        string    `json:"tipo"`
		DuracionMin int       `json:"duracion_min"`
		FechaHora   time.Time `json:"fecha_hora"`
	}
	if !jsonPeticion(w, r, &p) {
		return
	}
	v, err := m.Servicio.CrearActividad(sesionActual(r), p.Tipo, p.DuracionMin, p.FechaHora)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusCreated, v)
}
func (m *Manejador) crearPeso(w http.ResponseWriter, r *http.Request) {
	var p struct {
		PesoKg     float64   `json:"peso_kg"`
		Registrado time.Time `json:"registrado"`
	}
	if !jsonPeticion(w, r, &p) {
		return
	}
	v, err := m.Servicio.CrearPeso(sesionActual(r), p.PesoKg, p.Registrado)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusCreated, v)
}
