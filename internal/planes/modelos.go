package planes

import "time"

type Cliente struct {
	ID               uint   `json:"ID"`
	Nombre           string `json:"Nombre"`
	Correo           string `json:"Correo"`
	ObjetivoCalorico int    `json:"ObjetivoCalorico"`
	Planes           []Plan `json:"Planes,omitempty"`
}

type Plan struct {
	ID        uint
	ClienteID uint
	// UsuarioClienteID enlaza el plan con el perfil autenticado del modelo
	// completo. ClienteID se conserva temporalmente por compatibilidad con los
	// talleres anteriores y sus datos.
	UsuarioClienteID *uint `gorm:"column:usuario_cliente_id;index"`
	NutricionistaID  *uint `gorm:"column:nutricionista_id;index"`
	Cliente          *Cliente
	Nombre           string
	CaloriasDiarias  int
	Estado           string
	Creado           time.Time `gorm:"not null;autoCreateTime"`
	// Dueno es el nombre de la cuenta que creó el plan. Sale del token en
	// POST /planes, nunca del cuerpo, y es la llave con la que Avisos busca
	// a quién mandarle el aviso cuando el plan cambia de estado.
	Dueno string `gorm:"not null;default:''"`
}

var estadosValidos = map[string]bool{
	"solicitado":  true,
	"en_revision": true,
	"activo":      true,
	"finalizado":  true,
}

func (Cliente) TableName() string {
	return "clientes"
}

func (Plan) TableName() string {
	return "planes"
}
