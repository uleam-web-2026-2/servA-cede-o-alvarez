package tickets

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/respuesta"
)

type Ticket struct {
	ID        int    `json:"id"`
	Titulo    string `json:"titulo"`
	Prioridad string `json:"prioridad"`
	Estado    string `json:"estado"`
}

type Almacen struct {
	mu     sync.Mutex
	ultimo int
	items  map[int]Ticket
}

func NuevoAlmacen() *Almacen {
	return &Almacen{
		items: make(map[int]Ticket),
	}
}

func (a *Almacen) crear(titulo, prioridad string) Ticket {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.ultimo++

	t := Ticket{
		ID:        a.ultimo,
		Titulo:    titulo,
		Prioridad: prioridad,
		Estado:    "abierto",
	}

	a.items[t.ID] = t

	return t
}

func (a *Almacen) obtener(id int) (Ticket, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	t, ok := a.items[id]

	return t, ok
}

func (a *Almacen) listar() []Ticket {
	a.mu.Lock()
	defer a.mu.Unlock()

	lista := make([]Ticket, 0, len(a.items))

	for i := 1; i <= a.ultimo; i++ {
		if t, ok := a.items[i]; ok {
			lista = append(lista, t)
		}
	}

	return lista
}

type entradaCrear struct {
	Titulo    string `json:"titulo"`
	Prioridad string `json:"prioridad"`
}

var prioridadesValidas = map[string]bool{
	"baja":  true,
	"media": true,
	"alta":  true,
}

func (a *Almacen) Listar(w http.ResponseWriter, r *http.Request) {
	respuesta.Exito(w, http.StatusOK, a.listar())
}

func (a *Almacen) Obtener(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))

	if err != nil || id <= 0 {
		respuesta.Error(
			w,
			http.StatusBadRequest,
			"id_invalido",
			"el id debe ser un entero positivo",
		)
		return
	}

	t, ok := a.obtener(id)

	if !ok {
		respuesta.Error(
			w,
			http.StatusNotFound,
			"no_encontrado",
			"no existe un ticket con ese id",
		)
		return
	}

	respuesta.Exito(w, http.StatusOK, t)
}

func (a *Almacen) Crear(w http.ResponseWriter, r *http.Request) {
	var entrada entradaCrear

	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()

	if err := dec.Decode(&entrada); err != nil {
		responderErrorDecodificacion(w, err)
		return
	}

	if err := dec.Decode(&struct{}{}); err != io.EOF {
		responderErrorDecodificacion(w, err)
		return
	}

	titulo := strings.TrimSpace(entrada.Titulo)
	if len(titulo) < 5 {
		respuesta.Error(
			w,
			http.StatusUnprocessableEntity,
			"datos_invalidos",
			"el titulo debe tener al menos 5 caracteres",
		)
		return
	}

	prioridad := strings.ToLower(strings.TrimSpace(entrada.Prioridad))
	if !prioridadesValidas[prioridad] {
		respuesta.Error(
			w,
			http.StatusUnprocessableEntity,
			"datos_invalidos",
			"la prioridad debe ser baja, media o alta",
		)
		return
	}

	t := a.crear(titulo, prioridad)

	respuesta.Exito(w, http.StatusCreated, t)
}

func responderErrorDecodificacion(w http.ResponseWriter, err error) {
	var limite *http.MaxBytesError
	if errors.As(err, &limite) {
		respuesta.Error(
			w,
			http.StatusRequestEntityTooLarge,
			"cuerpo_demasiado_grande",
			"el cuerpo no debe superar 1 MB",
		)
		return
	}

	respuesta.Error(
		w,
		http.StatusBadRequest,
		"cuerpo_malformado",
		"el cuerpo debe ser JSON con los campos titulo y prioridad",
	)
}

func Explotar(w http.ResponseWriter, r *http.Request) {
	var t *Ticket

	_ = t.Titulo
}
