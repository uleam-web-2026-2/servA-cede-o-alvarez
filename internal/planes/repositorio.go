package planes

import "errors"

// ErrNoExiste identifica una fila que no está en la base de datos,
// independientemente del adaptador de persistencia utilizado.
var ErrNoExiste = errors.New("no existe el plan")

// ErrTienePagos: el plan tiene pagos registrados y la base no deja borrarlo.
var ErrTienePagos = errors.New("el plan tiene pagos registrados")

// ErrNoPuedeQuedarPagado: un pago aprobado llegó cuando el plan ya no puede
// pasar a «pagada» (por ejemplo, el nutricionista lo finalizó antes).
var ErrNoPuedeQuedarPagado = errors.New("transicion_no_permitida: el plan ya no puede pasar a pagada")

// ErrSinPerfil indica que la cuenta que solicita el plan no tiene un perfil
// de negocio en «usuarios», así que el plan no se puede vincular a ella.
var ErrSinPerfil = errors.New("la cuenta no tiene un perfil de cliente")

// ErrPerfilNoCliente indica que el perfil elegido como dueño no es de un cliente.
var ErrPerfilNoCliente = errors.New("el perfil indicado no es de un cliente")

// Perfil es lo que el servicio necesita saber del dueño de un plan.
type Perfil struct {
	ID     uint
	Cuenta string
	Rol    string
}

// Repositorio es el contrato que necesita el servicio. GORM y sqlc lo
// implementan en internal/almacen.
type Repositorio interface {
	Crear(plan *Plan) error
	PerfilIDPorCuenta(cuenta string) (uint, error)
	PerfilPorID(id uint) (Perfil, error)
	ClienteExiste(clienteID uint) bool
	Listar(estado string) ([]Plan, error)
	ListarClientes() ([]Cliente, error)
	Buscar(id uint) (Plan, error)
	Guardar(plan *Plan) error
	Borrar(id uint) (int64, error)
}
