package planes

type Cliente struct {
	ID               uint   `json:"ID"`
	Nombre           string `json:"Nombre"`
	Correo           string `json:"Correo"`
	ObjetivoCalorico int    `json:"ObjetivoCalorico"`
	Planes           []Plan `json:"Planes,omitempty"`
}

type Plan struct {
	ID              uint     `json:"ID"`
	ClienteID       uint     `json:"ClienteID"`
	Cliente         *Cliente `json:"Cliente,omitempty"`
	Nombre          string   `json:"Nombre"`
	CaloriasDiarias int      `json:"CaloriasDiarias"`
	Estado          string   `json:"Estado"`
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
