package seguimiento

import (
	"errors"
	"strings"
	"time"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

var (
	ErrProhibido      = errors.New("no tiene permiso para consultar este recurso")
	ErrDatosInvalidos = errors.New("los datos no cumplen las reglas del negocio")
)

type Servicio struct{ repo Repositorio }

func NuevoServicio(repo Repositorio) *Servicio { return &Servicio{repo: repo} }

func (s *Servicio) usuarioActual(actual sesion.Sesion) (Usuario, error) {
	return s.repo.UsuarioPorCuenta(actual.Nombre)
}

// alcance dice qué registros puede listar la sesión: nil para el nutricionista
// (ve todos, sin necesitar perfil) o el id del perfil del cliente. hay=false
// cuando el cliente todavía no tiene perfil: no tiene registros que ver.
func (s *Servicio) alcance(actual sesion.Sesion) (filtro *uint, hay bool, err error) {
	if actual.Rol == sesion.RolNutricionista {
		return nil, true, nil
	}
	u, err := s.usuarioActual(actual)
	if errors.Is(err, ErrNoExiste) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &u.ID, true, nil
}
func (s *Servicio) Usuarios(actual sesion.Sesion) ([]Usuario, error) {
	if actual.Rol != sesion.RolNutricionista {
		return nil, ErrProhibido
	}
	return s.repo.ListarUsuarios()
}
func (s *Servicio) Objetivos(actual sesion.Sesion) ([]Objetivo, error) {
	f, hay, err := s.alcance(actual)
	if err != nil || !hay {
		return []Objetivo{}, err
	}
	return s.repo.ListarObjetivos(f)
}
func (s *Servicio) Alimentos() ([]Alimento, error) { return s.repo.ListarAlimentos() }
func (s *Servicio) Planes(actual sesion.Sesion) ([]PlanAlimenticio, error) {
	f, hay, err := s.alcance(actual)
	if err != nil || !hay {
		return []PlanAlimenticio{}, err
	}
	return s.repo.ListarPlanes(f)
}
func (s *Servicio) puedeVerPlan(actual sesion.Sesion, planID uint) error {
	if actual.Rol == sesion.RolNutricionista {
		_, err := s.repo.BuscarPlan(planID)
		return err
	}
	u, err := s.usuarioActual(actual)
	if err != nil {
		return err
	}
	p, err := s.repo.BuscarPlan(planID)
	if err != nil {
		return err
	}
	if p.ClienteID != u.ID {
		return ErrProhibido
	}
	return nil
}
func (s *Servicio) Comidas(actual sesion.Sesion, planID uint) ([]Comida, error) {
	if err := s.puedeVerPlan(actual, planID); err != nil {
		return nil, err
	}
	return s.repo.ListarComidas(planID)
}
func (s *Servicio) Detalles(actual sesion.Sesion, comidaID uint) ([]DetalleComida, error) {
	c, err := s.repo.BuscarComida(comidaID)
	if err != nil {
		return nil, err
	}
	if err := s.puedeVerPlan(actual, c.PlanID); err != nil {
		return nil, err
	}
	return s.repo.ListarDetalles(comidaID)
}
func (s *Servicio) Consumos(actual sesion.Sesion) ([]Consumo, error) {
	f, hay, err := s.alcance(actual)
	if err != nil || !hay {
		return []Consumo{}, err
	}
	return s.repo.ListarConsumos(f)
}
func (s *Servicio) CrearConsumo(actual sesion.Sesion, alimentoID uint, cantidad float64, registrado time.Time) (Consumo, error) {
	if actual.Rol != sesion.RolCliente {
		return Consumo{}, ErrProhibido
	}
	if alimentoID == 0 || cantidad <= 0 || registrado.IsZero() || registrado.After(time.Now().Add(time.Minute)) || !s.repo.AlimentoExiste(alimentoID) {
		return Consumo{}, ErrDatosInvalidos
	}
	u, err := s.usuarioActual(actual)
	if err != nil {
		return Consumo{}, err
	}
	v := Consumo{UsuarioID: u.ID, AlimentoID: alimentoID, CantidadG: cantidad, Registrado: registrado}
	return v, s.repo.CrearConsumo(&v)
}
func (s *Servicio) Actividades(actual sesion.Sesion) ([]ActividadFisica, error) {
	f, hay, err := s.alcance(actual)
	if err != nil || !hay {
		return []ActividadFisica{}, err
	}
	return s.repo.ListarActividades(f)
}
func (s *Servicio) CrearActividad(actual sesion.Sesion, tipo string, duracion int, fecha time.Time) (ActividadFisica, error) {
	if actual.Rol != sesion.RolCliente {
		return ActividadFisica{}, ErrProhibido
	}
	tipo = strings.TrimSpace(tipo)
	if tipo == "" || duracion <= 0 || duracion > 1440 || fecha.IsZero() || fecha.After(time.Now().Add(time.Minute)) {
		return ActividadFisica{}, ErrDatosInvalidos
	}
	u, err := s.usuarioActual(actual)
	if err != nil {
		return ActividadFisica{}, err
	}
	v := ActividadFisica{UsuarioID: u.ID, Tipo: tipo, DuracionMin: duracion, FechaHora: fecha}
	return v, s.repo.CrearActividad(&v)
}
func (s *Servicio) Pesos(actual sesion.Sesion) ([]RegistroPeso, error) {
	f, hay, err := s.alcance(actual)
	if err != nil || !hay {
		return []RegistroPeso{}, err
	}
	return s.repo.ListarPesos(f)
}
func (s *Servicio) CrearPeso(actual sesion.Sesion, peso float64, registrado time.Time) (RegistroPeso, error) {
	if actual.Rol != sesion.RolCliente {
		return RegistroPeso{}, ErrProhibido
	}
	if peso < 20 || peso > 500 || registrado.IsZero() || registrado.After(time.Now().Add(time.Minute)) {
		return RegistroPeso{}, ErrDatosInvalidos
	}
	u, err := s.usuarioActual(actual)
	if err != nil {
		return RegistroPeso{}, err
	}
	v := RegistroPeso{UsuarioID: u.ID, PesoKg: peso, Registrado: registrado}
	return v, s.repo.CrearPeso(&v)
}
