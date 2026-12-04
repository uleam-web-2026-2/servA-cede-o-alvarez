package seguimiento

import (
	"errors"

	"gorm.io/gorm"
)

var ErrNoExiste = errors.New("el recurso no existe")

type Repositorio interface {
	UsuarioPorCuenta(string) (Usuario, error)
	ListarUsuarios() ([]Usuario, error)
	ListarObjetivos(*uint) ([]Objetivo, error)
	ListarAlimentos() ([]Alimento, error)
	AlimentoExiste(uint) bool
	ListarPlanes(*uint) ([]PlanAlimenticio, error)
	BuscarPlan(uint) (PlanAlimenticio, error)
	ListarComidas(uint) ([]Comida, error)
	BuscarComida(uint) (Comida, error)
	ListarDetalles(uint) ([]DetalleComida, error)
	ListarConsumos(*uint) ([]Consumo, error)
	CrearConsumo(*Consumo) error
	ListarActividades(*uint) ([]ActividadFisica, error)
	CrearActividad(*ActividadFisica) error
	ListarPesos(*uint) ([]RegistroPeso, error)
	CrearPeso(*RegistroPeso) error
}

type RepositorioGorm struct{ DB *gorm.DB }

func noEncontrado[T any](resultado *gorm.DB, valor T) (T, error) {
	if errors.Is(resultado.Error, gorm.ErrRecordNotFound) {
		return valor, ErrNoExiste
	}
	return valor, resultado.Error
}

func (r *RepositorioGorm) UsuarioPorCuenta(cuenta string) (Usuario, error) {
	var v Usuario
	return noEncontrado(r.DB.Where("cuenta_nombre = ?", cuenta).First(&v), v)
}
func (r *RepositorioGorm) ListarUsuarios() ([]Usuario, error) {
	var v []Usuario
	return v, r.DB.Order("id").Find(&v).Error
}
func (r *RepositorioGorm) ListarObjetivos(id *uint) ([]Objetivo, error) {
	var v []Objetivo
	q := r.DB.Order("id")
	if id != nil {
		q = q.Where("usuario_id = ?", *id)
	}
	return v, q.Find(&v).Error
}
func (r *RepositorioGorm) ListarAlimentos() ([]Alimento, error) {
	var v []Alimento
	return v, r.DB.Order("nombre").Find(&v).Error
}
func (r *RepositorioGorm) AlimentoExiste(id uint) bool {
	var n int64
	return r.DB.Model(&Alimento{}).Where("id = ?", id).Count(&n).Error == nil && n == 1
}
func (r *RepositorioGorm) ListarPlanes(clienteID *uint) ([]PlanAlimenticio, error) {
	var v []PlanAlimenticio
	q := r.DB.Where("usuario_cliente_id IS NOT NULL").Order("id")
	if clienteID != nil {
		q = q.Where("usuario_cliente_id = ?", *clienteID)
	}
	return v, q.Find(&v).Error
}
func (r *RepositorioGorm) BuscarPlan(id uint) (PlanAlimenticio, error) {
	var v PlanAlimenticio
	return noEncontrado(r.DB.Where("usuario_cliente_id IS NOT NULL").First(&v, id), v)
}
func (r *RepositorioGorm) ListarComidas(planID uint) ([]Comida, error) {
	var v []Comida
	return v, r.DB.Where("plan_id = ?", planID).Order("dia_plan, id").Find(&v).Error
}
func (r *RepositorioGorm) BuscarComida(id uint) (Comida, error) {
	var v Comida
	return noEncontrado(r.DB.First(&v, id), v)
}
func (r *RepositorioGorm) ListarDetalles(comidaID uint) ([]DetalleComida, error) {
	var v []DetalleComida
	return v, r.DB.Where("comida_id = ?", comidaID).Order("id").Find(&v).Error
}
func (r *RepositorioGorm) ListarConsumos(id *uint) ([]Consumo, error) {
	var v []Consumo
	q := r.DB.Order("registrado desc")
	if id != nil {
		q = q.Where("usuario_id = ?", *id)
	}
	return v, q.Find(&v).Error
}
func (r *RepositorioGorm) CrearConsumo(v *Consumo) error { return r.DB.Create(v).Error }
func (r *RepositorioGorm) ListarActividades(id *uint) ([]ActividadFisica, error) {
	var v []ActividadFisica
	q := r.DB.Order("fecha_hora desc")
	if id != nil {
		q = q.Where("usuario_id = ?", *id)
	}
	return v, q.Find(&v).Error
}
func (r *RepositorioGorm) CrearActividad(v *ActividadFisica) error { return r.DB.Create(v).Error }
func (r *RepositorioGorm) ListarPesos(id *uint) ([]RegistroPeso, error) {
	var v []RegistroPeso
	q := r.DB.Order("registrado desc")
	if id != nil {
		q = q.Where("usuario_id = ?", *id)
	}
	return v, q.Find(&v).Error
}
func (r *RepositorioGorm) CrearPeso(v *RegistroPeso) error { return r.DB.Create(v).Error }
