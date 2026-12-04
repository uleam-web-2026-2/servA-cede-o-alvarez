package planes

import "errors"

// ErrNoExiste identifica una fila que no está en la base de datos,
// independientemente del adaptador de persistencia utilizado.
var ErrNoExiste = errors.New("no existe el plan")

// Repositorio es el contrato que necesita el servicio. GORM y sqlc lo
// implementan en internal/almacen.
type Repositorio interface {
	Crear(plan *Plan) error
	PerfilIDPorCuenta(cuenta string) (uint, error)
	ClienteExiste(clienteID uint) bool
	Listar(estado string) ([]Plan, error)
	ListarClientes() ([]Cliente, error)
	Buscar(id uint) (Plan, error)
	Guardar(plan *Plan) error
	Borrar(id uint) (int64, error)
}
