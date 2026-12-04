package seguimiento

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

var (
	ErrProhibido      = errors.New("no tiene permiso para consultar este recurso")
	ErrDatosInvalidos = errors.New("los datos no cumplen las reglas del negocio")
	// ErrAlimentoRepetido también es ErrDatosInvalidos: la tabla admite cada
	// alimento una sola vez por comida (UNIQUE comida_id, alimento_id).
	ErrAlimentoRepetido = fmt.Errorf("%w: el alimento ya está en esta comida", ErrDatosInvalidos)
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
func (s *Servicio) MiPerfil(actual sesion.Sesion) (Usuario, error) {
	return s.usuarioActual(actual)
}

func (s *Servicio) filtroSolicitado(actual sesion.Sesion, solicitado *uint) (*uint, bool, error) {
	f, hay, err := s.alcance(actual)
	if err != nil || !hay {
		return f, hay, err
	}
	if actual.Rol == sesion.RolNutricionista {
		if solicitado != nil {
			usuario, err := s.repo.UsuarioPorID(*solicitado)
			if err != nil {
				return nil, false, err
			}
			if usuario.Rol != sesion.RolCliente {
				return nil, false, ErrDatosInvalidos
			}
		}
		return solicitado, true, nil
	}
	if solicitado != nil && (f == nil || *solicitado != *f) {
		return nil, false, ErrProhibido
	}
	return f, true, nil
}

func (s *Servicio) Objetivos(actual sesion.Sesion, solicitado *uint) ([]Objetivo, error) {
	f, hay, err := s.filtroSolicitado(actual, solicitado)
	if err != nil || !hay {
		return []Objetivo{}, err
	}
	return s.repo.ListarObjetivos(f)
}

func validarObjetivo(usuarioID uint, peso float64, calorias int, inicio time.Time, fin *time.Time) bool {
	return usuarioID > 0 && peso >= 20 && peso <= 500 && calorias >= 1200 && calorias <= 3000 &&
		!inicio.IsZero() && (fin == nil || !fin.Before(inicio))
}

func (s *Servicio) CrearObjetivo(actual sesion.Sesion, v Objetivo) (Objetivo, error) {
	if actual.Rol != sesion.RolNutricionista {
		return Objetivo{}, ErrProhibido
	}
	usuario, err := s.repo.UsuarioPorID(v.UsuarioID)
	if err != nil {
		return Objetivo{}, err
	}
	if usuario.Rol != sesion.RolCliente || !validarObjetivo(v.UsuarioID, v.PesoMetaKg, v.CaloriasDiariasMeta, v.FechaInicio, v.FechaObjetivo) {
		return Objetivo{}, ErrDatosInvalidos
	}
	v.ID = 0
	return v, s.repo.CrearObjetivo(&v)
}

func (s *Servicio) ActualizarObjetivo(actual sesion.Sesion, id uint, cambios Objetivo) (Objetivo, error) {
	if actual.Rol != sesion.RolNutricionista {
		return Objetivo{}, ErrProhibido
	}
	v, err := s.repo.BuscarObjetivo(id)
	if err != nil {
		return Objetivo{}, err
	}
	if !validarObjetivo(v.UsuarioID, cambios.PesoMetaKg, cambios.CaloriasDiariasMeta, cambios.FechaInicio, cambios.FechaObjetivo) {
		return Objetivo{}, ErrDatosInvalidos
	}
	v.PesoMetaKg, v.CaloriasDiariasMeta = cambios.PesoMetaKg, cambios.CaloriasDiariasMeta
	v.FechaInicio, v.FechaObjetivo = cambios.FechaInicio, cambios.FechaObjetivo
	return v, s.repo.GuardarObjetivo(&v)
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

var momentosValidos = map[string]bool{"desayuno": true, "media_manana": true, "almuerzo": true, "media_tarde": true, "cena": true}

func (s *Servicio) CrearComida(actual sesion.Sesion, planID uint, v Comida) (Comida, error) {
	if actual.Rol != sesion.RolNutricionista {
		return Comida{}, ErrProhibido
	}
	if err := s.puedeVerPlan(actual, planID); err != nil {
		return Comida{}, err
	}
	v.Nombre, v.Momento = strings.TrimSpace(v.Nombre), strings.TrimSpace(v.Momento)
	if v.DiaPlan <= 0 || v.Nombre == "" || !momentosValidos[v.Momento] {
		return Comida{}, ErrDatosInvalidos
	}
	v.ID, v.PlanID = 0, planID
	return v, s.repo.CrearComida(&v)
}

func (s *Servicio) ActualizarComida(actual sesion.Sesion, id uint, cambios Comida) (Comida, error) {
	if actual.Rol != sesion.RolNutricionista {
		return Comida{}, ErrProhibido
	}
	v, err := s.repo.BuscarComida(id)
	if err != nil {
		return Comida{}, err
	}
	if err := s.puedeVerPlan(actual, v.PlanID); err != nil {
		return Comida{}, err
	}
	cambios.Nombre, cambios.Momento = strings.TrimSpace(cambios.Nombre), strings.TrimSpace(cambios.Momento)
	if cambios.DiaPlan <= 0 || cambios.Nombre == "" || !momentosValidos[cambios.Momento] {
		return Comida{}, ErrDatosInvalidos
	}
	v.DiaPlan, v.Momento, v.Nombre = cambios.DiaPlan, cambios.Momento, cambios.Nombre
	return v, s.repo.GuardarComida(&v)
}

func (s *Servicio) BorrarComida(actual sesion.Sesion, id uint) error {
	if actual.Rol != sesion.RolNutricionista {
		return ErrProhibido
	}
	v, err := s.repo.BuscarComida(id)
	if err != nil {
		return err
	}
	if err := s.puedeVerPlan(actual, v.PlanID); err != nil {
		return err
	}
	filas, err := s.repo.BorrarComida(id)
	if err == nil && filas == 0 {
		return ErrNoExiste
	}
	return err
}

func (s *Servicio) CrearDetalle(actual sesion.Sesion, comidaID uint, v DetalleComida) (DetalleComida, error) {
	if actual.Rol != sesion.RolNutricionista {
		return DetalleComida{}, ErrProhibido
	}
	comida, err := s.repo.BuscarComida(comidaID)
	if err != nil {
		return DetalleComida{}, err
	}
	if err := s.puedeVerPlan(actual, comida.PlanID); err != nil {
		return DetalleComida{}, err
	}
	if v.AlimentoID == 0 || v.CantidadG <= 0 || !s.repo.AlimentoExiste(v.AlimentoID) {
		return DetalleComida{}, ErrDatosInvalidos
	}
	if s.repo.AlimentoEnComida(comidaID, v.AlimentoID, 0) {
		return DetalleComida{}, ErrAlimentoRepetido
	}
	v.ID, v.ComidaID = 0, comidaID
	return v, s.repo.CrearDetalle(&v)
}

func (s *Servicio) ActualizarDetalle(actual sesion.Sesion, id uint, cambios DetalleComida) (DetalleComida, error) {
	if actual.Rol != sesion.RolNutricionista {
		return DetalleComida{}, ErrProhibido
	}
	v, err := s.repo.BuscarDetalle(id)
	if err != nil {
		return DetalleComida{}, err
	}
	comida, err := s.repo.BuscarComida(v.ComidaID)
	if err != nil {
		return DetalleComida{}, err
	}
	if err := s.puedeVerPlan(actual, comida.PlanID); err != nil {
		return DetalleComida{}, err
	}
	if cambios.AlimentoID == 0 || cambios.CantidadG <= 0 || !s.repo.AlimentoExiste(cambios.AlimentoID) {
		return DetalleComida{}, ErrDatosInvalidos
	}
	if s.repo.AlimentoEnComida(v.ComidaID, cambios.AlimentoID, v.ID) {
		return DetalleComida{}, ErrAlimentoRepetido
	}
	v.AlimentoID, v.CantidadG = cambios.AlimentoID, cambios.CantidadG
	return v, s.repo.GuardarDetalle(&v)
}

func (s *Servicio) BorrarDetalle(actual sesion.Sesion, id uint) error {
	if actual.Rol != sesion.RolNutricionista {
		return ErrProhibido
	}
	v, err := s.repo.BuscarDetalle(id)
	if err != nil {
		return err
	}
	comida, err := s.repo.BuscarComida(v.ComidaID)
	if err != nil {
		return err
	}
	if err := s.puedeVerPlan(actual, comida.PlanID); err != nil {
		return err
	}
	filas, err := s.repo.BorrarDetalle(id)
	if err == nil && filas == 0 {
		return ErrNoExiste
	}
	return err
}

func (s *Servicio) Consumos(actual sesion.Sesion, solicitado *uint) ([]Consumo, error) {
	f, hay, err := s.filtroSolicitado(actual, solicitado)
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
func (s *Servicio) Actividades(actual sesion.Sesion, solicitado *uint) ([]ActividadFisica, error) {
	f, hay, err := s.filtroSolicitado(actual, solicitado)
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
func (s *Servicio) Pesos(actual sesion.Sesion, solicitado *uint) ([]RegistroPeso, error) {
	f, hay, err := s.filtroSolicitado(actual, solicitado)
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
