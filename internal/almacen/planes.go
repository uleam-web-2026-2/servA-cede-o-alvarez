package almacen

import (
	"errors"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/planes"
	"gorm.io/gorm"
)

// PlanesGorm implementa las operaciones que todavía usan GORM.
type PlanesGorm struct {
	DB *gorm.DB
}

var _ planes.Repositorio = (*PlanesGorm)(nil)

func (r *PlanesGorm) Crear(plan *planes.Plan) error {
	return r.DB.Create(plan).Error
}

func (r *PlanesGorm) PerfilIDPorCuenta(cuenta string) (uint, error) {
	var perfil struct{ ID uint }
	err := r.DB.Table("usuarios").Select("id").Where("cuenta_nombre = ?", cuenta).Take(&perfil).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, planes.ErrSinPerfil
	}
	return perfil.ID, err
}

func (r *PlanesGorm) PerfilPorID(id uint) (planes.Perfil, error) {
	var fila struct {
		ID           uint
		CuentaNombre string
		Rol          string
	}
	err := r.DB.Table("usuarios").Select("id, cuenta_nombre, rol").Where("id = ?", id).Take(&fila).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return planes.Perfil{}, planes.ErrSinPerfil
	}
	return planes.Perfil{ID: fila.ID, Cuenta: fila.CuentaNombre, Rol: fila.Rol}, err
}

func (r *PlanesGorm) ClienteExiste(clienteID uint) bool {
	var total int64
	return r.DB.Model(&planes.Cliente{}).Where("id = ?", clienteID).Count(&total).Error == nil && total > 0
}

func (r *PlanesGorm) Listar(estado string) ([]planes.Plan, error) {
	var lista []planes.Plan
	consulta := r.DB.Preload("Cliente").Order("id")
	if estado != "" {
		consulta = consulta.Where("estado = ?", estado)
	}
	return lista, consulta.Find(&lista).Error
}

func (r *PlanesGorm) ListarClientes() ([]planes.Cliente, error) {
	var clientes []planes.Cliente
	err := r.DB.Preload("Planes").Order("id").Find(&clientes).Error
	return clientes, err
}

func (r *PlanesGorm) Buscar(id uint) (planes.Plan, error) {
	var plan planes.Plan
	err := r.DB.Preload("Cliente").First(&plan, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return planes.Plan{}, planes.ErrNoExiste
	}
	return plan, err
}

func (r *PlanesGorm) Guardar(plan *planes.Plan) error {
	return r.DB.Save(plan).Error
}

func (r *PlanesGorm) Borrar(id uint) (int64, error) {
	res := r.DB.Delete(&planes.Plan{}, id)
	if esErrorPG(res.Error, codigoClaveForanea) {
		// solicitudes_pago apunta al plan: un plan con pagos no se borra.
		return 0, planes.ErrTienePagos
	}
	return res.RowsAffected, res.Error
}
