// Package reportes calcula los reportes del nutricionista: cuántos planes hay
// en cada estado, qué alimentos se consumen más y cómo convierte cada origen
// del embudo de la red social. Se consultan por GraphQL; el resto de la API
// sigue siendo REST.
package reportes

import (
	"context"
	"errors"
	"time"
)

// ErrSinPermiso: los reportes muestran datos de todos los clientes; solo el nutricionista.
var ErrSinPermiso = errors.New("solo el nutricionista puede ver los reportes")

// ErrNoExiste: el cliente pedido no existe.
var ErrNoExiste = errors.New("no existe")

// Quien es la persona que pide el reporte, como la ve el negocio.
type Quien struct {
	Nombre     string
	Administra bool
}

// EstadosPlan en el orden de la máquina de estados, para que el reporte los
// muestre todos, también los que tienen cero planes.
var EstadosPlan = []string{"solicitado", "en_revision", "activo", "pagada", "finalizado", "cancelado"}

// MediosPago en el orden en que se muestran, también los que no tienen pagos.
var MediosPago = []string{"tarjeta", "efectivo", "deuna"}

// PagosMedio resume los pagos de un medio. Un pago por confirmar que ya pasó
// su hora cuenta como vencido aunque nadie lo haya consultado todavía.
type PagosMedio struct {
	Medio        string
	Aprobados    int
	PorConfirmar int
	Vencidos     int
	Anulados     int
	Rechazados   int
	// MontoCobrado: suma de los pagos aprobados, en centavos.
	MontoCobrado int
}

// RepositorioPagos es aparte de Repositorio para no cambiar esa interfaz.
type RepositorioPagos interface {
	PagosPorMedio(ctx context.Context) ([]PagosMedio, error)
}

type EstadoCantidad struct {
	Estado   string
	Cantidad int
}

type PlanResumen struct {
	ID               uint
	Nombre           string
	CaloriasDiarias  int
	Estado           string
	Creado           time.Time
	UsuarioClienteID *uint
}

type Cliente struct {
	ID     uint
	Nombre string
	Correo string
}

type AlimentoConsumido struct {
	AlimentoID    uint
	Nombre        string
	Veces         int
	GramosTotales float64
	Clientes      int
}

type OrigenEmbudo struct {
	Origen          string
	Registrados     int
	PagaronConCupon int
}

type Repositorio interface {
	ContarPlanesPorEstado(ctx context.Context) ([]EstadoCantidad, error)
	PlanesConEstado(ctx context.Context, estado string) ([]PlanResumen, error)
	PlanesDeCliente(ctx context.Context, usuarioID uint) ([]PlanResumen, error)
	Cliente(ctx context.Context, usuarioID uint) (Cliente, error)
	AlimentosMasConsumidos(ctx context.Context, limite int) ([]AlimentoConsumido, error)
	EmbudoPorOrigen(ctx context.Context) ([]OrigenEmbudo, error)
}

type Servicio struct {
	repo  Repositorio
	pagos RepositorioPagos
}

func NuevoServicio(repo Repositorio) *Servicio { return &Servicio{repo: repo} }

// ContarPagosCon conecta el reporte de pagos por medio.
func (s *Servicio) ContarPagosCon(r RepositorioPagos) { s.pagos = r }

// PagosPorMedio devuelve tarjeta, efectivo y DeUna, en ese orden, también los
// que no tienen pagos.
func (s *Servicio) PagosPorMedio(ctx context.Context, q Quien) ([]PagosMedio, error) {
	if err := permitir(q); err != nil {
		return nil, err
	}
	porMedio := map[string]PagosMedio{}
	if s.pagos != nil {
		contados, err := s.pagos.PagosPorMedio(ctx)
		if err != nil {
			return nil, err
		}
		for _, c := range contados {
			porMedio[c.Medio] = c
		}
	}
	salida := make([]PagosMedio, 0, len(MediosPago))
	for _, medio := range MediosPago {
		fila := porMedio[medio]
		fila.Medio = medio
		salida = append(salida, fila)
	}
	return salida, nil
}

func permitir(q Quien) error {
	if !q.Administra {
		return ErrSinPermiso
	}
	return nil
}

// PlanesPorEstado devuelve todos los estados, en orden, con su cantidad.
func (s *Servicio) PlanesPorEstado(ctx context.Context, q Quien) ([]EstadoCantidad, error) {
	if err := permitir(q); err != nil {
		return nil, err
	}
	contados, err := s.repo.ContarPlanesPorEstado(ctx)
	if err != nil {
		return nil, err
	}
	cantidades := make(map[string]int, len(contados))
	for _, c := range contados {
		cantidades[c.Estado] = c.Cantidad
	}
	salida := make([]EstadoCantidad, 0, len(EstadosPlan))
	for _, estado := range EstadosPlan {
		salida = append(salida, EstadoCantidad{Estado: estado, Cantidad: cantidades[estado]})
	}
	return salida, nil
}

func (s *Servicio) PlanesConEstado(ctx context.Context, q Quien, estado string) ([]PlanResumen, error) {
	if err := permitir(q); err != nil {
		return nil, err
	}
	return s.repo.PlanesConEstado(ctx, estado)
}

func (s *Servicio) PlanesDeCliente(ctx context.Context, q Quien, usuarioID uint) ([]PlanResumen, error) {
	if err := permitir(q); err != nil {
		return nil, err
	}
	return s.repo.PlanesDeCliente(ctx, usuarioID)
}

func (s *Servicio) Cliente(ctx context.Context, q Quien, usuarioID uint) (Cliente, error) {
	if err := permitir(q); err != nil {
		return Cliente{}, err
	}
	return s.repo.Cliente(ctx, usuarioID)
}

// LimiteAlimentos acota cuántos alimentos devuelve el ranking.
const (
	LimiteAlimentosPorDefecto = 5
	LimiteAlimentosMaximo     = 20
)

func (s *Servicio) AlimentosMasConsumidos(ctx context.Context, q Quien, limite int) ([]AlimentoConsumido, error) {
	if err := permitir(q); err != nil {
		return nil, err
	}
	if limite < 1 {
		limite = LimiteAlimentosPorDefecto
	}
	if limite > LimiteAlimentosMaximo {
		limite = LimiteAlimentosMaximo
	}
	return s.repo.AlimentosMasConsumidos(ctx, limite)
}

func (s *Servicio) EmbudoPorOrigen(ctx context.Context, q Quien) ([]OrigenEmbudo, error) {
	if err := permitir(q); err != nil {
		return nil, err
	}
	return s.repo.EmbudoPorOrigen(ctx)
}
