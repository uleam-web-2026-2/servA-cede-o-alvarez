package planes

import (
	"errors"
	"fmt"
)

// Hito 3 · Las reglas de permiso, en el negocio. «Solo el nutricionista cambia
// el estado» vivía en el enrutador (SoloRol) y «el cliente crea a su nombre»,
// en el manejador. El servidor MCP es otra puerta que no pasa por ahí: si las
// reglas se quedan en HTTP, la IA se las salta. Por eso bajan al servicio y
// las dos puertas (HTTP y MCP) las usan.

// ErrSinPermiso: la persona no tiene el rol para esa acción (403).
var ErrSinPermiso = errors.New("sin permiso")

// ErrFaltaCliente: el nutricionista registra un plan sin decir para quién (422).
var ErrFaltaCliente = errors.New("indique el perfil del cliente (UsuarioClienteID)")

// ErrDatosPlan: nombre vacío o calorías fuera de 1200 a 3000 (422).
var ErrDatosPlan = errors.New("el nombre es obligatorio y las calorias deben estar entre 1200 y 3000")

// CambiarEstadoPor: solo quien ve todos los planes (el nutricionista) cambia
// el estado. Después, la máquina de estados de siempre.
func (s *ServicioPlan) CambiarEstadoPor(v Visor, id uint, nuevo string) (Plan, error) {
	if !v.VeTodo {
		return Plan{}, fmt.Errorf("%w: solo el nutricionista cambia el estado de un plan", ErrSinPermiso)
	}
	return s.CambiarEstadoComo(id, nuevo, v.Cuenta)
}

// CrearPor: un cliente crea el plan a su nombre, diga lo que diga el pedido.
// El nutricionista lo registra para el perfil del cliente que indique.
func (s *ServicioPlan) CrearPor(v Visor, plan *Plan, usuarioClienteID uint) error {
	nombre, ok := validarCamposPlan(plan.Nombre, plan.CaloriasDiarias)
	if !ok {
		return ErrDatosPlan
	}
	plan.Nombre = nombre
	if !v.VeTodo {
		plan.Dueno = v.Cuenta
		plan.ClienteID = nil
		plan.UsuarioClienteID = nil
		return s.Crear(plan)
	}
	if usuarioClienteID == 0 {
		return ErrFaltaCliente
	}
	return s.CrearParaCliente(plan, usuarioClienteID, v.Cuenta)
}
