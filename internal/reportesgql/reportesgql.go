// Package reportesgql es la puerta GraphQL de los reportes (POST /graphql).
// Como las otras puertas, llama al servicio (internal/reportes) y nunca a la base.
package reportesgql

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	graphql "github.com/graph-gophers/graphql-go"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/reportes"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

// Esquema es el contrato de los reportes. Es el mismo texto que docs/esquema.graphql.
//
//go:embed esquema.graphql
var Esquema string

// ProfundidadMaxima es el límite contra las consultas anidadas a propósito
// para tumbar el servidor (PlanReporte → Cliente → PlanReporte → …). El
// enunciado pide 8 o menos; los reportes del cliente web usan hasta 3.
const ProfundidadMaxima = 6

// Rutas registra POST /graphql: sin token, 401; con un rol que no es
// nutricionista, 403. El límite de profundidad se revisa antes de ejecutar.
func Rutas(r chi.Router, tokens *sesion.Tokens, s *reportes.Servicio) {
	r.With(tokens.Autenticar, sesion.SoloRol(sesion.RolNutricionista)).Post("/graphql", Manejador(s).ServeHTTP)
}

// Manejador atiende una consulta GraphQL con el formato habitual
// {"query", "operationName", "variables"} y responde {"data", "errors"}.
func Manejador(s *reportes.Servicio) http.Handler {
	esquema := graphql.MustParseSchema(Esquema, &raiz{s: s},
		graphql.MaxDepth(ProfundidadMaxima),
		graphql.MaxParallelism(10),
	)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var pedido struct {
			Query         string         `json:"query"`
			OperationName string         `json:"operationName"`
			Variables     map[string]any `json:"variables"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&pedido); err != nil {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]string{{"message": "el cuerpo no es un JSON válido"}}})
			return
		}
		inicio := time.Now()
		resultado := esquema.Exec(r.Context(), pedido.Query, pedido.OperationName, pedido.Variables)
		s, _ := sesion.De(r)
		slog.Info("graphql", "usuario", s.Nombre, "operacion", pedido.OperationName, "ms", time.Since(inicio).Milliseconds(), "errores", len(resultado.Errors))
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(resultado)
	})
}

func quien(ctx context.Context) reportes.Quien {
	s, _ := sesion.DeContexto(ctx)
	return reportes.Quien{Nombre: s.Nombre, Administra: s.Administra()}
}

// ---- Resolvedores: un tipo por cada tipo del esquema. ----

type raiz struct{ s *reportes.Servicio }

func (r *raiz) PlanesPorEstado(ctx context.Context) ([]*estadoPlanes, error) {
	lista, err := r.s.PlanesPorEstado(ctx, quien(ctx))
	if err != nil {
		return nil, err
	}
	salida := make([]*estadoPlanes, 0, len(lista))
	for _, e := range lista {
		salida = append(salida, &estadoPlanes{s: r.s, e: e})
	}
	return salida, nil
}

// El argumento tiene valor por defecto en el esquema (limite: Int = 5), así
// que graphql-go lo entrega como int32 y no como puntero. Un valor menor que
// 1 lo corrige el servicio a 5, y uno mayor que 20 lo deja en 20.
func (r *raiz) AlimentosMasConsumidos(ctx context.Context, args struct{ Limite int32 }) ([]*alimentoConsumido, error) {
	lista, err := r.s.AlimentosMasConsumidos(ctx, quien(ctx), int(args.Limite))
	if err != nil {
		return nil, err
	}
	salida := make([]*alimentoConsumido, 0, len(lista))
	for _, a := range lista {
		salida = append(salida, &alimentoConsumido{a: a})
	}
	return salida, nil
}

func (r *raiz) EmbudoPorOrigen(ctx context.Context) ([]*origenEmbudo, error) {
	lista, err := r.s.EmbudoPorOrigen(ctx, quien(ctx))
	if err != nil {
		return nil, err
	}
	salida := make([]*origenEmbudo, 0, len(lista))
	for _, o := range lista {
		salida = append(salida, &origenEmbudo{o: o})
	}
	return salida, nil
}

func (r *raiz) PagosPorMedio(ctx context.Context) ([]*pagosMedio, error) {
	lista, err := r.s.PagosPorMedio(ctx, quien(ctx))
	if err != nil {
		return nil, err
	}
	salida := make([]*pagosMedio, 0, len(lista))
	for _, p := range lista {
		salida = append(salida, &pagosMedio{p: p})
	}
	return salida, nil
}

type pagosMedio struct{ p reportes.PagosMedio }

func (p *pagosMedio) Medio() string       { return p.p.Medio }
func (p *pagosMedio) Aprobados() int32    { return int32(p.p.Aprobados) }
func (p *pagosMedio) PorConfirmar() int32 { return int32(p.p.PorConfirmar) }
func (p *pagosMedio) Vencidos() int32     { return int32(p.p.Vencidos) }
func (p *pagosMedio) Anulados() int32     { return int32(p.p.Anulados) }
func (p *pagosMedio) Rechazados() int32   { return int32(p.p.Rechazados) }
func (p *pagosMedio) MontoCobrado() int32 { return int32(p.p.MontoCobrado) }

type estadoPlanes struct {
	s *reportes.Servicio
	e reportes.EstadoCantidad
}

func (e *estadoPlanes) Estado() string  { return e.e.Estado }
func (e *estadoPlanes) Cantidad() int32 { return int32(e.e.Cantidad) }
func (e *estadoPlanes) Planes(ctx context.Context) ([]*planReporte, error) {
	lista, err := e.s.PlanesConEstado(ctx, quien(ctx), e.e.Estado)
	return planesDe(e.s, lista), err
}

type planReporte struct {
	s *reportes.Servicio
	p reportes.PlanResumen
}

func planesDe(s *reportes.Servicio, lista []reportes.PlanResumen) []*planReporte {
	salida := make([]*planReporte, 0, len(lista))
	for _, p := range lista {
		salida = append(salida, &planReporte{s: s, p: p})
	}
	return salida
}

func (p *planReporte) ID() graphql.ID         { return graphql.ID(strconv.FormatUint(uint64(p.p.ID), 10)) }
func (p *planReporte) Nombre() string         { return p.p.Nombre }
func (p *planReporte) CaloriasDiarias() int32 { return int32(p.p.CaloriasDiarias) }
func (p *planReporte) Estado() string         { return p.p.Estado }
func (p *planReporte) Creado() string         { return p.p.Creado.UTC().Format(time.RFC3339) }
func (p *planReporte) Cliente(ctx context.Context) (*cliente, error) {
	if p.p.UsuarioClienteID == nil {
		return nil, nil
	}
	c, err := p.s.Cliente(ctx, quien(ctx), *p.p.UsuarioClienteID)
	if errors.Is(err, reportes.ErrNoExiste) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &cliente{s: p.s, c: c}, nil
}

type cliente struct {
	s *reportes.Servicio
	c reportes.Cliente
}

func (c *cliente) ID() graphql.ID { return graphql.ID(strconv.FormatUint(uint64(c.c.ID), 10)) }
func (c *cliente) Nombre() string { return c.c.Nombre }
func (c *cliente) Correo() string { return c.c.Correo }
func (c *cliente) Planes(ctx context.Context) ([]*planReporte, error) {
	lista, err := c.s.PlanesDeCliente(ctx, quien(ctx), c.c.ID)
	return planesDe(c.s, lista), err
}

type alimentoConsumido struct{ a reportes.AlimentoConsumido }

func (a *alimentoConsumido) Alimento() *alimento {
	return &alimento{id: a.a.AlimentoID, nombre: a.a.Nombre}
}
func (a *alimentoConsumido) Veces() int32           { return int32(a.a.Veces) }
func (a *alimentoConsumido) GramosTotales() float64 { return a.a.GramosTotales }
func (a *alimentoConsumido) Clientes() int32        { return int32(a.a.Clientes) }

type alimento struct {
	id     uint
	nombre string
}

func (a *alimento) ID() graphql.ID { return graphql.ID(strconv.FormatUint(uint64(a.id), 10)) }
func (a *alimento) Nombre() string { return a.nombre }

type origenEmbudo struct{ o reportes.OrigenEmbudo }

func (o *origenEmbudo) Origen() string         { return o.o.Origen }
func (o *origenEmbudo) Registrados() int32     { return int32(o.o.Registrados) }
func (o *origenEmbudo) PagaronConCupon() int32 { return int32(o.o.PagaronConCupon) }
func (o *origenEmbudo) Conversion() float64 {
	if o.o.Registrados == 0 {
		return 0
	}
	return float64(o.o.PagaronConCupon) / float64(o.o.Registrados)
}
