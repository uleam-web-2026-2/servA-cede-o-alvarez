package transporte

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/asistente"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/respuesta"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

// Mensajes para la persona. El detalle técnico va al registro, nunca aquí.
const (
	MensajeNoEntendio     = "Tu frase no tiene un alimento del catálogo. Intenta de nuevo con algo como «desayuné dos huevos y un banano»."
	MensajeNoDisponible   = "El asistente no está disponible en este momento. Puedes registrar el consumo a mano."
	MensajeLimiteSuperado = "Usaste el asistente muchas veces en la última hora. Puedes seguir registrando tus consumos a mano."
)

// Asistente es la puerta HTTP del asistente de consumos: la misma regla del
// negocio (internal/asistente), con sesión, límite por usuario y registro.
type Asistente struct {
	Asistente *asistente.Asistente
	// Limite es cuántas llamadas por hora tiene cada usuario (LIMITE_IA_POR_HORA).
	Limite int
}

// Rutas registra POST /consumos/interpretar. Solo el cliente registra
// consumos, así que solo él usa el asistente. El límite va después del
// guardia: cuenta por usuario, no por IP.
func (a *Asistente) Rutas(r chi.Router, tokens *sesion.Tokens) {
	porHora := httprate.Limit(a.Limite, time.Hour,
		httprate.WithKeyFuncs(porUsuario),
		httprate.WithLimitHandler(func(w http.ResponseWriter, r *http.Request) {
			s, _ := sesion.De(r)
			slog.Info("asistente", "usuario", s.Nombre, "resultado", "limite")
			respuesta.Error(w, http.StatusTooManyRequests, "limite_ia", MensajeLimiteSuperado)
		}))
	r.With(tokens.Autenticar, sesion.SoloRol(sesion.RolCliente), porHora).Post("/consumos/interpretar", a.interpretar)
}

func porUsuario(r *http.Request) (string, error) {
	s, _ := sesion.De(r)
	return "asistente:" + s.Nombre, nil
}

func (a *Asistente) interpretar(w http.ResponseWriter, r *http.Request) {
	var pedido struct {
		Texto string `json:"texto"`
	}
	decodificador := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10))
	decodificador.DisallowUnknownFields()
	if err := decodificador.Decode(&pedido); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "el cuerpo no es un JSON válido")
		return
	}
	s, _ := sesion.De(r)
	inicio := time.Now()
	sugerencia, err := a.Asistente.Interpretar(r.Context(), pedido.Texto)
	registro := []any{"usuario", s.Nombre, "ms", time.Since(inicio).Milliseconds(), "letras", len([]rune(pedido.Texto))}

	switch {
	case err == nil:
		slog.Info("asistente", append(registro, "resultado", "ok", "consumos", len(sugerencia.Consumos))...)
		respuesta.Exito(w, http.StatusOK, sugerencia)
	case errors.Is(err, asistente.ErrFraseInvalida), errors.Is(err, asistente.ErrNoEntendio):
		slog.Info("asistente", append(registro, "resultado", "no_entendido", "detalle", err.Error())...)
		respuesta.Error(w, http.StatusUnprocessableEntity, "frase_no_entendida", MensajeNoEntendio)
	case errors.Is(err, asistente.ErrNoDisponible):
		slog.Warn("asistente", append(registro, "resultado", "no_disponible", "detalle", err.Error())...)
		respuesta.Error(w, http.StatusServiceUnavailable, "ia_no_disponible", MensajeNoDisponible)
	default:
		slog.Error("asistente", append(registro, "resultado", "error", "detalle", err.Error())...)
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo interpretar la frase")
	}
}
