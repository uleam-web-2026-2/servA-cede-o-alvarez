package pagos

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/planes"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/respuesta"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

type Manejador struct{ Servicio *Servicio }

func NuevoManejador(s *Servicio) *Manejador { return &Manejador{Servicio: s} }

func (m *Manejador) Rutas(r chi.Router, tokens *sesion.Tokens) {
	a := r.With(tokens.Autenticar)
	a.Post("/planes/{id}/pago", m.pagar)
	a.Get("/planes/{id}/pago", m.ver)
	a.Post("/planes/{id}/pago/confirmar", m.confirmar)
}

func (m *Manejador) pagar(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 32)
	if err != nil || id == 0 {
		respuesta.Error(w, http.StatusBadRequest, "id_invalido", "el id debe ser positivo")
		return
	}
	var p PagoNuevo
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "el cuerpo no es JSON válido")
		return
	}
	s, ok := sesion.De(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "inicie sesión")
		return
	}
	v, err := m.Servicio.PagarCon(r.Context(), uint(id), s.Nombre, p)
	if err != nil {
		m.error(w, err)
		return
	}
	respuesta.Exito(w, http.StatusAccepted, v)
}

func (m *Manejador) ver(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 32)
	if err != nil || id == 0 {
		respuesta.Error(w, http.StatusBadRequest, "id_invalido", "el id debe ser positivo")
		return
	}
	s, ok := sesion.De(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "inicie sesión")
		return
	}
	v, err := m.Servicio.VerComo(r.Context(), uint(id), planes.Visor{Cuenta: s.Nombre, VeTodo: s.Administra()})
	if err != nil {
		m.error(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, v)
}

// confirmar: el nutricionista confirma el pago en efectivo (sin comprobante) o
// con DeUna (con el número de comprobante de la transferencia).
func (m *Manejador) confirmar(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 32)
	if err != nil || id == 0 {
		respuesta.Error(w, http.StatusBadRequest, "id_invalido", "el id debe ser positivo")
		return
	}
	s, ok := sesion.De(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "inicie sesión")
		return
	}
	// El cuerpo es opcional: el efectivo no lleva comprobante; DeUna, sí.
	var cuerpo struct {
		Comprobante string `json:"comprobante"`
	}
	if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil && !errors.Is(err, io.EOF) {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "el cuerpo no es JSON válido")
		return
	}
	v, err := m.Servicio.ConfirmarConComprobante(r.Context(), uint(id), planes.Visor{Cuenta: s.Nombre, VeTodo: s.Administra()}, cuerpo.Comprobante)
	if err != nil {
		m.error(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, v)
}

func (m *Manejador) error(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, planes.ErrSinPermiso):
		respuesta.Error(w, http.StatusForbidden, "prohibido", err.Error())
	case errors.Is(err, planes.ErrNoExiste):
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", "no existe ese plan")
	case errors.Is(err, ErrPagoAnulado):
		respuesta.Error(w, http.StatusConflict, "pago_anulado", err.Error())
	case errors.Is(err, ErrPagoVencido):
		respuesta.Error(w, http.StatusConflict, "pago_vencido", err.Error())
	case errors.Is(err, ErrPagoYaConfirmado):
		respuesta.Error(w, http.StatusConflict, "pago_ya_confirmado", err.Error())
	case errors.Is(err, ErrSeConfirmaSolo):
		respuesta.Error(w, http.StatusConflict, "pago_con_tarjeta", err.Error())
	case errors.Is(err, ErrFaltaComprobante):
		respuesta.Error(w, http.StatusUnprocessableEntity, "comprobante_requerido", err.Error())
	case errors.Is(err, ErrMedioNoPermitido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "medio_no_permitido", err.Error())
	case errors.Is(err, ErrNoEsDueno):
		respuesta.Error(w, http.StatusForbidden, "prohibido", err.Error())
	case errors.Is(err, ErrPagoEnCurso):
		respuesta.Error(w, http.StatusConflict, "pago_en_curso", err.Error())
	case errors.Is(err, ErrTarjetaNoPermitida):
		respuesta.Error(w, http.StatusUnprocessableEntity, "tarjeta_no_permitida", err.Error())
	case errors.Is(err, ErrNoSePuedePagar):
		respuesta.Error(w, http.StatusUnprocessableEntity, "pago_no_permitido", err.Error())
	case errors.Is(err, ErrNoPago):
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", err.Error())
	default:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo completar el pago")
	}
}
