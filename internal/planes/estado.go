package planes

import "slices"

// siguientes define la máquina de estados del negocio. Cada clave contiene
// los estados a los que se puede avanzar desde ese estado.
var siguientes = map[string][]string{
	"solicitado":  {"en_revision"},
	"en_revision": {"activo"},
	"activo":      {"pagada", "finalizado"},
	"pagada":      {"finalizado"},
	"finalizado":  {},
}

func puedePasar(de, a string) bool {
	return slices.Contains(siguientes[de], a)
}
