package planes

import "slices"

// siguientes define la máquina de estados del negocio. Cada clave contiene
// los estados a los que se puede avanzar desde ese estado.
// Un plan se puede cancelar mientras no esté pagado: desde solicitado, en
// revisión o activo (aunque tenga un pago por confirmar, que se anula).
var siguientes = map[string][]string{
	"solicitado":  {"en_revision", "cancelado"},
	"en_revision": {"activo", "cancelado"},
	"activo":      {"pagada", "cancelado"},
	"pagada":      {"finalizado"},
	"finalizado":  {},
	"cancelado":   {},
}

func puedePasar(de, a string) bool {
	return slices.Contains(siguientes[de], a)
}
