package planes

type Cliente struct {
	ID               uint   `json:"ID"`
	Nombre           string `json:"Nombre"`
	Correo           string `json:"Correo"`
	ObjetivoCalorico int    `json:"ObjetivoCalorico"`
	Planes           []Plan `json:"Planes,omitempty"`
}

type Plan struct {
	ID              uint
	ClienteID       uint
	Cliente         *Cliente
	Nombre          string
	CaloriasDiarias int
	Estado          string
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
