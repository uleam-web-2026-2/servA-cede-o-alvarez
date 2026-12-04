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
func filtroUsuario(actual sesion.Sesion, u Usuario) *uint {
	if actual.Rol == sesion.RolNutricionista {
		return nil
	}
	return &u.ID
}
func (s *Servicio) Usuarios(actual sesion.Sesion) ([]Usuario, error) {
	if actual.Rol != sesion.RolNutricionista {
		return nil, ErrProhibido
	}
	return s.repo.ListarUsuarios()
}
func (s *Servicio) Objetivos(actual sesion.Sesion) ([]Objetivo, error) {
	u, err := s.usuarioActual(actual)
	if err != nil {
		return nil, err
	}
	return s.repo.ListarObjetivos(filtroUsuario(actual, u))
}
func (s *Servicio) Alimentos() ([]Alimento, error) { return s.repo.ListarAlimentos() }
func (s *Servicio) Planes(actual sesion.Sesion) ([]PlanAlimenticio, error) {
	u, err := s.usuarioActual(actual)
	if err != nil {
		return nil, err
	}
	return s.repo.ListarPlanes(filtroUsuario(actual, u))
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
	u, err := s.usuarioActual(actual)
	if err != nil {
		return nil, err
	}
	return s.repo.ListarConsumos(filtroUsuario(actual, u))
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
	u, err := s.usuarioActual(actual)
	if err != nil {
		return nil, err
	}
	return s.repo.ListarActividades(filtroUsuario(actual, u))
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
	u, err := s.usuarioActual(actual)
	if err != nil {
		return nil, err
	}
	return s.repo.ListarPesos(filtroUsuario(actual, u))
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
