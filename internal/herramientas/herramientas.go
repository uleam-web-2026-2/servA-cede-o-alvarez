// Package herramientas es el servidor MCP: la puerta por la que un asistente
// de IA usa NutriBalance, con los permisos de la persona que le dio su token.
//
// Es otra puerta, como los manejadores HTTP: llama al servicio de planes y
// nunca a la base. Por eso no importa gorm, database/sql ni el código de sqlc.
package herramientas

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/planes"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

// Plan es lo que ve el asistente de un plan de alimentación.
type Plan struct {
	ID              uint      `json:"id"`
	Nombre          string    `json:"nombre"`
	CaloriasDiarias int       `json:"calorias_diarias"`
	Estado          string    `json:"estado"`
	Cliente         string    `json:"cliente"`
	Creado          time.Time `json:"creado"`
}

func dePlan(p planes.Plan) Plan {
	return Plan{ID: p.ID, Nombre: p.Nombre, CaloriasDiarias: p.CaloriasDiarias, Estado: p.Estado, Cliente: p.Dueno, Creado: p.Creado}
}

// Parámetros de cada herramienta. La etiqueta jsonschema es la descripción
// que lee el asistente: está escrita para él.
type (
	FiltroPlanes struct {
		Estado string `json:"estado,omitempty" jsonschema:"opcional: solicitado, en_revision, activo, pagada o finalizado"`
	}
	ConID struct {
		ID uint `json:"id" jsonschema:"el número del plan"`
	}
	NuevoPlan struct {
		Nombre           string `json:"nombre" jsonschema:"nombre del plan, por ejemplo Plan semanal"`
		CaloriasDiarias  int    `json:"calorias_diarias" jsonschema:"calorías por día, de 1200 a 3000"`
		UsuarioClienteID uint   `json:"usuario_cliente_id,omitempty" jsonschema:"solo si quien pide es nutricionista: el perfil del cliente que recibe el plan; un cliente siempre lo crea para sí mismo"`
	}
	CambioDeEstado struct {
		ID     uint   `json:"id" jsonschema:"el número del plan"`
		Estado string `json:"estado" jsonschema:"el estado nuevo: en_revision o finalizado; activo pasa primero a pagada con un pago aprobado"`
	}
	ListaDePlanes struct {
		Planes []Plan `json:"planes"`
	}
)

// Nuevo arma el servidor MCP con sus cuatro herramientas. Quedan fuera borrar
// un plan (no se deshace) y pagar (pide una tarjeta).
func Nuevo(s *planes.ServicioPlan) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "nutribalance", Version: "1.0.0"}, nil)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "mis_planes",
		Description: "Lista los planes de alimentación que la persona puede ver: los suyos si es cliente, o todos si es nutricionista. Se puede filtrar por estado.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in FiltroPlanes) (*mcp.CallToolResult, ListaDePlanes, error) {
		v := visor(req)
		lista, err := s.ListarPara(v, strings.TrimSpace(in.Estado))
		salida := ListaDePlanes{Planes: []Plan{}}
		for _, p := range lista {
			salida.Planes = append(salida.Planes, dePlan(p))
		}
		return nil, salida, registrar("mis_planes", v, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "ver_plan",
		Description: "Muestra un plan de alimentación por su número, si la persona lo puede ver.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ConID) (*mcp.CallToolResult, Plan, error) {
		v := visor(req)
		p, err := s.BuscarPara(v, in.ID)
		return nil, dePlan(p), registrar("ver_plan", v, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "solicitar_plan",
		Description: "Crea una solicitud de plan de alimentación. Un cliente la crea a su nombre; un nutricionista la registra para el cliente que indique. Queda en estado solicitado hasta que el nutricionista la revise.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in NuevoPlan) (*mcp.CallToolResult, Plan, error) {
		v := visor(req)
		p := planes.Plan{Nombre: in.Nombre, CaloriasDiarias: in.CaloriasDiarias}
		err := s.CrearPor(v, &p, in.UsuarioClienteID)
		return nil, dePlan(p), registrar("solicitar_plan", v, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "cambiar_estado",
		Description: "Cambia el estado de un plan: solicitado a en_revision, en_revision a activo y pagada a finalizado. Un plan activo solo puede pasar a pagada mediante un pago aprobado. Solo un nutricionista. El cliente dueño del plan recibe el aviso en vivo.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in CambioDeEstado) (*mcp.CallToolResult, Plan, error) {
		v := visor(req)
		p, err := s.CambiarEstadoPor(v, in.ID, strings.TrimSpace(in.Estado))
		return nil, dePlan(p), registrar("cambiar_estado", v, err)
	})

	return srv
}

// visor sale del token que revisó el guardia (ver puerta.go): el asistente es
// la persona, nunca más que ella.
func visor(req *mcp.CallToolRequest) planes.Visor {
	s, _ := req.Extra.TokenInfo.Extra["sesion"].(sesion.Sesion)
	return planes.Visor{Cuenta: s.Nombre, VeTodo: s.Administra()}
}

// registrar deja constancia de lo que hizo la IA, para quién y con qué
// resultado, y traduce el error del negocio al mismo código que daría la API.
// Nunca se registra el token.
func registrar(herramienta string, v planes.Visor, err error) error {
	resultado := "ok"
	if err != nil {
		resultado = err.Error()
	}
	slog.Info("mcp", "herramienta", herramienta, "usuario", v.Cuenta, "resultado", resultado)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, planes.ErrSinPermiso):
		return errors.New("403: " + err.Error())
	case errors.Is(err, planes.ErrNoExiste):
		// Como la API: un plan ajeno no se confirma ni se niega.
		return errors.New("404: no existe un plan con ese número")
	case errors.Is(err, planes.ErrDatosPlan), errors.Is(err, planes.ErrFaltaCliente),
		errors.Is(err, planes.ErrSinPerfil), errors.Is(err, planes.ErrPerfilNoCliente),
		strings.HasPrefix(err.Error(), "transicion_no_permitida"), strings.HasPrefix(err.Error(), "estado_no_permitido"):
		return errors.New("422: " + err.Error())
	default:
		return errors.New("500: no se pudo completar la operación")
	}
}
