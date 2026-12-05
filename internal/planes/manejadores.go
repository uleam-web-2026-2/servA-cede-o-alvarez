package planes

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/respuesta"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

type Manejador struct {
	Servicio *ServicioPlan
}

func NuevoManejador(servicio *ServicioPlan) *Manejador {
	return &Manejador{Servicio: servicio}
}

func (m *Manejador) Rutas(r chi.Router, tokenArgs ...*sesion.Tokens) {
	if len(tokenArgs) == 0 || tokenArgs[0] == nil {
		r.Post("/planes", m.crear)
		r.Get("/planes", m.listar)
		r.Get("/planes/{id}", m.verUno)
		r.Patch("/planes/{id}", m.cambiarEstado)
		r.Put("/planes/{id}", m.actualizar)
		r.Delete("/planes/{id}", m.borrar)
		r.Get("/clientes", m.listarClientes)
		return
	}
	tokens := tokenArgs[0]
	conSesion := r.With(tokens.Autenticar)
	conSesion.Post("/planes", m.crear)
	conSesion.Get("/planes", m.listar)
	conSesion.Get("/planes/{id}", m.verUno)

	soloNutricionista := conSesion.With(sesion.SoloRol(sesion.RolNutricionista))
	// Las fichas de «clientes» tienen datos personales de todos: solo el nutricionista.
	soloNutricionista.Get("/clientes", m.listarClientes)
	soloNutricionista.Patch("/planes/{id}", m.cambiarEstado)
	soloNutricionista.Put("/planes/{id}", m.actualizar)
	soloNutricionista.Delete("/planes/{id}", m.borrar)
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

	if err := dec.Decode(destino); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "el cuerpo no es un JSON valido")
		return false
	}

	return true
}

func validarCamposPlan(nombre string, calorias int) (string, bool) {
	nombre = strings.TrimSpace(nombre)

	if nombre == "" {
		return "", false
	}

	if calorias < 1200 || calorias > 3000 {
		return "", false
	}

	return nombre, true
}

func (m *Manejador) crear(w http.ResponseWriter, r *http.Request) {
	var entrada CrearPlanPeticion
	if !leerJSON(w, r, &entrada) {
		return
	}

	plan := entrada.aEntidad()
	// El dueño del plan es quien inició sesión: sale del token, no del cuerpo.
	// CrearPlanPeticion no tiene campo Dueno, así que el cliente no puede
	// escribir otro nombre. Con esto el plan sabe de quién es y a quién
	// avisarle cuando el nutricionista cambie su estado.
	actual, conSesion := sesion.De(r)
	if conSesion {
		plan.Dueno = actual.Nombre
	}
	nombre, ok := validarCamposPlan(plan.Nombre, plan.CaloriasDiarias)
	if !ok {
		respuesta.Error(
			w,
			http.StatusUnprocessableEntity,
			"datos_invalidos",
			"el nombre es obligatorio y las calorias deben estar entre 1200 y 3000",
		)
		return
	}

	plan.Nombre = nombre
	var err error
	if conSesion && actual.Rol == sesion.RolCliente {
		// Un cliente solicita su plan para sí mismo: el dueño sale del token y
		// la ficha histórica de «clientes» no se elige desde el cuerpo.
		plan.ClienteID = nil
		err = m.Servicio.Crear(&plan)
		if errors.Is(err, ErrSinPerfil) {
			respuesta.Error(w, http.StatusUnprocessableEntity, "sin_perfil", "la cuenta todavía no tiene un perfil de cliente")
			return
		}
	} else {
		if conSesion && actual.Rol != sesion.RolNutricionista {
			respuesta.Error(w, http.StatusForbidden, "prohibido", "solo un nutricionista puede registrar un plan para otra persona")
			return
		}
		// Quien registra un plan para otra persona (el nutricionista) indica el
		// perfil del cliente dueño; la ficha histórica es opcional.
		if entrada.UsuarioClienteID == 0 ||
			(plan.ClienteID != nil && !m.Servicio.ClienteExiste(*plan.ClienteID)) {
			respuesta.Error(w, http.StatusUnprocessableEntity, "cliente_no_existe", "indique el perfil del cliente (UsuarioClienteID) y, si la usa, una ficha existente")
			return
		}
		creador := ""
		if conSesion {
			creador = actual.Nombre
		}
		err = m.Servicio.CrearParaCliente(&plan, entrada.UsuarioClienteID, creador)
		if errors.Is(err, ErrSinPerfil) || errors.Is(err, ErrPerfilNoCliente) {
			respuesta.Error(w, http.StatusUnprocessableEntity, "cliente_no_existe", "el perfil indicado no existe o no es de un cliente")
			return
		}
	}
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo guardar el plan")
		return
	}

	respuesta.Exito(w, http.StatusCreated, nuevaPlanRespuesta(plan))
}

func (m *Manejador) listar(w http.ResponseWriter, r *http.Request) {
	estado := strings.TrimSpace(r.URL.Query().Get("estado"))

	if estado != "" {
		if !estadosValidos[estado] {
			respuesta.Error(w, http.StatusUnprocessableEntity, "estado_invalido", "estado no valido")
			return
		}

	}

	lista, err := m.Servicio.ListarPara(visorDe(r), estado)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo listar los planes")
		return
	}

	respuesta.Exito(w, http.StatusOK, nuevasPlanesRespuestas(lista))
}

func (m *Manejador) verUno(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}

	plan, err := m.Servicio.BuscarPara(visorDe(r), id)
	if errors.Is(err, ErrNoExiste) {
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", "no existe un plan con ese id")
		return
	}

	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo buscar el plan")
		return
	}

	respuesta.Exito(w, http.StatusOK, nuevaPlanRespuesta(plan))
}

// visorDe dice qué planes puede ver quien hace la petición. El nutricionista
// ve todos; cualquier otra cuenta, solo los suyos. Sin sesión solo ocurre en
// las rutas sin guardia que usan las pruebas, y allí no se filtra.
func visorDe(r *http.Request) Visor {
	actual, ok := sesion.De(r)
	if !ok || actual.Rol == sesion.RolNutricionista {
		return Visor{Cuenta: actual.Nombre, VeTodo: true}
	}
	return Visor{Cuenta: actual.Nombre}
}

func (m *Manejador) actualizar(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}

	var entrada ActualizarPlanPeticion
	if !leerJSON(w, r, &entrada) {
		return
	}

	_, ok = validarCamposPlan(entrada.Nombre, entrada.CaloriasDiarias)
	if !ok {
		respuesta.Error(
			w,
			http.StatusUnprocessableEntity,
			"datos_invalidos",
			"el nombre es obligatorio y las calorias deben estar entre 1200 y 3000",
		)
		return
	}

	actualizado, err := m.Servicio.Actualizar(id, entrada.aEntidad())
	if errors.Is(err, ErrNoExiste) {
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", "no existe un plan con ese id")
		return
	}

	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo actualizar el plan")
		return
	}

	respuesta.Exito(w, http.StatusOK, nuevaPlanRespuesta(actualizado))
}

func (m *Manejador) cambiarEstado(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}

	var entrada struct {
		Estado string `json:"Estado"`
	}
	if !leerJSON(w, r, &entrada) {
		return
	}

	entrada.Estado = strings.TrimSpace(entrada.Estado)
	if _, existe := siguientes[entrada.Estado]; !existe {
		respuesta.Error(w, http.StatusUnprocessableEntity, "estado_no_permitido", "el estado indicado no existe")
		return
	}

	// La regla «solo el nutricionista» está en el servicio (la usa también el MCP).
	plan, err := m.Servicio.CambiarEstadoPor(visorDe(r), id, entrada.Estado)
	if errors.Is(err, ErrSinPermiso) {
		respuesta.Error(w, http.StatusForbidden, "prohibido", err.Error())
		return
	}
	if errors.Is(err, ErrNoExiste) {
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", "no existe un plan con ese id")
		return
	}
	if err != nil && strings.HasPrefix(err.Error(), "estado_no_permitido") {
		respuesta.Error(w, http.StatusUnprocessableEntity, "estado_no_permitido", "el estado indicado no existe")
		return
	}
	if err != nil {
		if strings.HasPrefix(err.Error(), "transicion_no_permitida") {
			respuesta.Error(w, http.StatusUnprocessableEntity, "transicion_no_permitida", err.Error())
			return
		}
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo buscar el plan")
		return
	}

	respuesta.Exito(w, http.StatusOK, nuevaPlanRespuesta(plan))
}

func (m *Manejador) borrar(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}

	filas, err := m.Servicio.Borrar(id)
	if errors.Is(err, ErrTienePagos) {
		respuesta.Error(w, http.StatusConflict, "plan_con_pagos", "el plan tiene pagos registrados y no se puede borrar")
		return
	}
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo borrar el plan")
		return
	}

	if filas == 0 {
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", "no existe un plan con ese id")
		return
	}

	respuesta.Exito(w, http.StatusOK, map[string]string{"mensaje": "plan borrado"})
}

func (m *Manejador) listarClientes(w http.ResponseWriter, r *http.Request) {
	clientes, err := m.Servicio.ListarClientes()
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "no se pudo listar los clientes")
		return
	}

	respuesta.Exito(w, http.StatusOK, nuevosClientesRespuestas(clientes))
}
