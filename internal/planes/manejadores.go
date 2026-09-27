package planes

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/respuesta"
	"gorm.io/gorm"
)

type Manejador struct {
	DB *gorm.DB
}

type entradaCrearPlan struct {
	ClienteID       uint
	Nombre          string
	CaloriasDiarias int
	Estado          string
}

type entradaActualizarPlan struct {
	Nombre          string
	CaloriasDiarias int
	Estado          string
}

func (m *Manejador) Rutas(r chi.Router) {
	r.Post("/planes", m.crear)
	r.Get("/planes", m.listar)
	r.Get("/planes/{id}", m.verUno)
	r.Put("/planes/{id}", m.actualizar)
	r.Delete("/planes/{id}", m.borrar)
	r.Get("/clientes", m.listarClientes)
}

func leerID(w http.ResponseWriter, r *http.Request) (uint, bool) {
	n, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || n <= 0 {
		respuesta.Error(w, http.StatusBadRequest, "id_invalido", "el id debe ser un numero positivo")
		return 0, false
	}

	return uint(n), true
}

func leerJSON(w http.ResponseWriter, r *http.Request, destino any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(destino); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "el cuerpo no es un JSON valido")
		return false
	}

	return true
}

func (m *Manejador) validarCliente(clienteID uint) bool {
	var total int64
	m.DB.Model(&Cliente{}).Where("id = ?", clienteID).Count(&total)
	return total > 0
}

func validarCamposPlan(nombre string, calorias int, estado string) (string, string, bool) {
	nombre = strings.TrimSpace(nombre)
	estado = strings.TrimSpace(estado)

	if nombre == "" {
		return "", "", false
	}

	if calorias < 1200 || calorias > 3000 {
		return "", "", false
	}

	if !estadosValidos[estado] {
		return "", "", false
	}

	return nombre, estado, true
}

func (m *Manejador) crear(w http.ResponseWriter, r *http.Request) {
	var entrada entradaCrearPlan
	if !leerJSON(w, r, &entrada) {
		return
	}

	nombre, estado, ok := validarCamposPlan(entrada.Nombre, entrada.CaloriasDiarias, entrada.Estado)
	if !ok {
		respuesta.Error(
			w,
			http.StatusUnprocessableEntity,
			"datos_invalidos",
			"el nombre es obligatorio, las calorias deben estar entre 1200 y 3000, y el estado debe ser valido",
		)
		return
	}

	if !m.validarCliente(entrada.ClienteID) {
		respuesta.Error(w, http.StatusUnprocessableEntity, "cliente_no_existe", "el cliente indicado no existe")
		return
	}

	plan := Plan{
		ClienteID:       entrada.ClienteID,
		Nombre:          nombre,
		CaloriasDiarias: entrada.CaloriasDiarias,
		Estado:          estado,
	}

	if err := m.DB.Debug().Create(&plan).Error; err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo guardar el plan")
		return
	}

	respuesta.Exito(w, http.StatusCreated, plan)
}

func (m *Manejador) listar(w http.ResponseWriter, r *http.Request) {
	var lista []Plan
	estado := strings.TrimSpace(r.URL.Query().Get("estado"))

	if estado != "" {
		if !estadosValidos[estado] {
			respuesta.Error(w, http.StatusUnprocessableEntity, "estado_invalido", "estado no valido")
			return
		}

	}

	consulta := m.DB.Debug().Preload("Cliente").Order("id")
	if estado != "" {
		consulta = consulta.Where("estado = ?", estado)
	}

	if err := consulta.Find(&lista).Error; err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo listar los planes")
		return
	}

	respuesta.Exito(w, http.StatusOK, lista)
}

func (m *Manejador) verUno(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}

	var plan Plan
	err := m.DB.Debug().Preload("Cliente").First(&plan, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", "no existe un plan con ese id")
		return
	}

	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo buscar el plan")
		return
	}

	respuesta.Exito(w, http.StatusOK, plan)
}

func (m *Manejador) actualizar(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}

	var entrada entradaActualizarPlan
	if !leerJSON(w, r, &entrada) {
		return
	}

	nombre, estado, ok := validarCamposPlan(entrada.Nombre, entrada.CaloriasDiarias, entrada.Estado)
	if !ok {
		respuesta.Error(
			w,
			http.StatusUnprocessableEntity,
			"datos_invalidos",
			"el nombre es obligatorio, las calorias deben estar entre 1200 y 3000, y el estado debe ser valido",
		)
		return
	}

	var existente Plan
	err := m.DB.Debug().First(&existente, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", "no existe un plan con ese id")
		return
	}

	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo buscar el plan")
		return
	}

	existente.Nombre = nombre
	existente.CaloriasDiarias = entrada.CaloriasDiarias
	existente.Estado = estado

	if err := m.DB.Debug().Save(&existente).Error; err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo actualizar el plan")
		return
	}

	respuesta.Exito(w, http.StatusOK, existente)
}

func (m *Manejador) borrar(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}

	res := m.DB.Debug().Delete(&Plan{}, id)
	if res.Error != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo borrar el plan")
		return
	}

	if res.RowsAffected == 0 {
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", "no existe un plan con ese id")
		return
	}

	respuesta.Exito(w, http.StatusOK, map[string]string{"mensaje": "plan borrado"})
}

func (m *Manejador) listarClientes(w http.ResponseWriter, r *http.Request) {
	var clientes []Cliente
	if err := m.DB.Debug().Preload("Planes").Order("id").Find(&clientes).Error; err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo listar los clientes")
		return
	}

	respuesta.Exito(w, http.StatusOK, clientes)
}
