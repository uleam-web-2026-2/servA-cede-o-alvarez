package planes

import "time"

// CrearPlanPeticion acepta únicamente los datos que el cliente puede elegir.
// ID y Estado se asignan en el servidor.
type CrearPlanPeticion struct {
	ClienteID uint `json:"ClienteID"`
	// UsuarioClienteID es el perfil del cliente dueño del plan. Solo lo usa el
	// nutricionista; cuando quien pide es un cliente, el dueño sale del token.
	UsuarioClienteID uint   `json:"UsuarioClienteID"`
	Nombre           string `json:"Nombre"`
	CaloriasDiarias  int    `json:"CaloriasDiarias"`
}

func (p CrearPlanPeticion) aEntidad() Plan {
	plan := Plan{Nombre: p.Nombre, CaloriasDiarias: p.CaloriasDiarias}
	if p.ClienteID > 0 {
		id := p.ClienteID
		plan.ClienteID = &id
	}
	return plan
}

// ActualizarPlanPeticion no permite cambiar el cliente, el ID ni el estado.
type ActualizarPlanPeticion struct {
	Nombre          string `json:"Nombre"`
	CaloriasDiarias int    `json:"CaloriasDiarias"`
}

func (p ActualizarPlanPeticion) aEntidad() Plan {
	return Plan{Nombre: p.Nombre, CaloriasDiarias: p.CaloriasDiarias}
}

type ClienteResumenRespuesta struct {
	ID               uint   `json:"ID"`
	Nombre           string `json:"Nombre"`
	Correo           string `json:"Correo"`
	ObjetivoCalorico int    `json:"ObjetivoCalorico"`
}

type PlanRespuesta struct {
	ID               uint                     `json:"ID"`
	ClienteID        *uint                    `json:"ClienteID,omitempty"`
	UsuarioClienteID *uint                    `json:"UsuarioClienteID,omitempty"`
	NutricionistaID  *uint                    `json:"NutricionistaID,omitempty"`
	Cliente          *ClienteResumenRespuesta `json:"Cliente,omitempty"`
	Nombre           string                   `json:"Nombre"`
	CaloriasDiarias  int                      `json:"CaloriasDiarias"`
	Estado           string                   `json:"Estado"`
	Creado           time.Time                `json:"Creado"`
	Dueno            string                   `json:"Dueno"`
}

type ClienteRespuesta struct {
	ID               uint            `json:"ID"`
	Nombre           string          `json:"Nombre"`
	Correo           string          `json:"Correo"`
	ObjetivoCalorico int             `json:"ObjetivoCalorico"`
	Planes           []PlanRespuesta `json:"Planes,omitempty"`
}

func nuevaPlanRespuesta(p Plan) PlanRespuesta {
	respuesta := PlanRespuesta{
		ID: p.ID, ClienteID: p.ClienteID, UsuarioClienteID: p.UsuarioClienteID,
		NutricionistaID: p.NutricionistaID, Nombre: p.Nombre,
		CaloriasDiarias: p.CaloriasDiarias, Estado: p.Estado, Creado: p.Creado, Dueno: p.Dueno,
	}
	if p.Cliente != nil {
		respuesta.Cliente = &ClienteResumenRespuesta{
			ID: p.Cliente.ID, Nombre: p.Cliente.Nombre,
			Correo: p.Cliente.Correo, ObjetivoCalorico: p.Cliente.ObjetivoCalorico,
		}
	}
	return respuesta
}

func nuevaClienteRespuesta(c Cliente) ClienteRespuesta {
	respuesta := ClienteRespuesta{
		ID: c.ID, Nombre: c.Nombre, Correo: c.Correo,
		ObjetivoCalorico: c.ObjetivoCalorico,
	}
	if len(c.Planes) > 0 {
		respuesta.Planes = make([]PlanRespuesta, 0, len(c.Planes))
		for _, plan := range c.Planes {
			respuesta.Planes = append(respuesta.Planes, nuevaPlanRespuesta(plan))
		}
	}
	return respuesta
}

func nuevasPlanesRespuestas(lista []Plan) []PlanRespuesta {
	respuestas := make([]PlanRespuesta, 0, len(lista))
	for _, plan := range lista {
		respuestas = append(respuestas, nuevaPlanRespuesta(plan))
	}
	return respuestas
}

func nuevosClientesRespuestas(lista []Cliente) []ClienteRespuesta {
	respuestas := make([]ClienteRespuesta, 0, len(lista))
	for _, cliente := range lista {
		respuestas = append(respuestas, nuevaClienteRespuesta(cliente))
	}
	return respuestas
}
