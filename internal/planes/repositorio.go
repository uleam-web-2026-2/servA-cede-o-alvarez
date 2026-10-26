package planes

import (
	"errors"

	"gorm.io/gorm"
)

// RepositorioPlan concentra el acceso de la aplicación a PostgreSQL.
type RepositorioPlan struct {
	DB *gorm.DB
}

func (r *RepositorioPlan) Buscar(id uint) (Plan, error) {
	var plan Plan
	err := r.DB.Debug().First(&plan, id).Error
	return plan, err
}

func (r *RepositorioPlan) Guardar(plan *Plan) error {
	return r.DB.Debug().Save(plan).Error
}

func (r *RepositorioPlan) Crear(plan *Plan) error {
	return r.DB.Debug().Create(plan).Error
}

func (r *RepositorioPlan) ClienteExiste(clienteID uint) bool {
	var total int64
	r.DB.Model(&Cliente{}).Where("id = ?", clienteID).Count(&total)
	return total > 0
}

func (r *RepositorioPlan) Listar(estado string) ([]Plan, error) {
	var lista []Plan
	consulta := r.DB.Debug().Preload("Cliente").Order("id")
	if estado != "" {
		consulta = consulta.Where("estado = ?", estado)
	}
	return lista, consulta.Find(&lista).Error
}

func (r *RepositorioPlan) ListarClientes() ([]Cliente, error) {
	var clientes []Cliente
	err := r.DB.Debug().Preload("Planes").Order("id").Find(&clientes).Error
	return clientes, err
}

func (r *RepositorioPlan) BuscarConCliente(id uint) (Plan, error) {
	var plan Plan
	err := r.DB.Debug().Preload("Cliente").First(&plan, id).Error
	return plan, err
}

func (r *RepositorioPlan) Borrar(id uint) (int64, error) {
	res := r.DB.Debug().Delete(&Plan{}, id)
	return res.RowsAffected, res.Error
}

func EsNoEncontrado(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
