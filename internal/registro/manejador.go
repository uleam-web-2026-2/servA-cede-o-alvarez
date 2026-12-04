package registro

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/respuesta"
)

type Manejador struct{ Servicio *Servicio }

// Registrar atiende POST /registro (público, con límite de intentos en main.go).
func (m *Manejador) Registrar(w http.ResponseWriter, r *http.Request) {
	var d Datos
	decodificador := json.NewDecoder(r.Body)
	decodificador.DisallowUnknownFields()
	if err := decodificador.Decode(&d); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "el cuerpo no es un JSON válido")
		return
	}
	token, err := m.Servicio.Registrar(r.Context(), d)
	var invalido ErrValidacion
	switch {
	case errors.As(err, &invalido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_invalidos", invalido.Mensaje)
	case errors.Is(err, ErrUsuarioExiste):
		respuesta.Error(w, http.StatusConflict, "usuario_existe", err.Error())
	case errors.Is(err, ErrCorreoExiste):
		respuesta.Error(w, http.StatusConflict, "correo_existe", err.Error())
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo crear la cuenta")
	default:
		respuesta.Exito(w, http.StatusCreated, map[string]string{"token": token})
	}
}
