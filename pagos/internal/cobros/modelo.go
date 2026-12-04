package cobros

import (
	"context"
	"errors"
)

const (
	EstadoProcesando = "procesando"
	EstadoAprobado   = "aprobado"
	EstadoRechazado  = "rechazado"
)

type Pedido struct {
	Clave   string `json:"clave"`
	PlanID  uint   `json:"plan_id"`
	Monto   int    `json:"monto"`
	Cupon   string `json:"cupon"`
	Tarjeta string `json:"tarjeta"`
}

type Resuelto struct {
	Clave        string `json:"clave"`
	PlanID       uint   `json:"plan_id"`
	Estado       string `json:"estado"`
	MontoCobrado int    `json:"monto_cobrado"`
	Motivo       string `json:"motivo"`
}

type Cobro struct {
	Clave        string
	PlanID       uint
	Monto        int
	Cupon        string
	MontoCobrado int
	TarjetaFinal string
	Estado       string
	Motivo       string
}

type Almacen interface {
	Registrar(context.Context, Cobro) (Cobro, bool, error)
	Terminar(context.Context, Cobro) error
	Descuento(context.Context, string) (int, bool, error)
}
type Pasarela interface {
	Cobrar(context.Context, string, string, int) (bool, string)
}
type Publicador interface {
	Publicar(context.Context, Resuelto) error
}

type Servicio struct {
	almacen  Almacen
	pasarela Pasarela
	salida   Publicador
}

var ErrEnCurso = errors.New("el cobro ya está en curso")

func NuevoServicio(a Almacen, p Pasarela, out Publicador) *Servicio {
	return &Servicio{almacen: a, pasarela: p, salida: out}
}

func (s *Servicio) Procesar(ctx context.Context, pedido Pedido) error {
	desc, activo, err := s.almacen.Descuento(ctx, pedido.Cupon)
	if err != nil {
		return err
	}
	monto := pedido.Monto
	if activo {
		monto = monto * (100 - desc) / 100
	}
	c, nuevo, err := s.almacen.Registrar(ctx, Cobro{Clave: pedido.Clave, PlanID: pedido.PlanID, Monto: pedido.Monto, Cupon: pedido.Cupon, MontoCobrado: monto, Estado: EstadoProcesando, TarjetaFinal: ultimos4(pedido.Tarjeta)})
	if err != nil {
		return err
	}
	if !nuevo && c.Estado != EstadoProcesando {
		return s.salida.Publicar(ctx, Resuelto{Clave: c.Clave, PlanID: c.PlanID, Estado: c.Estado, MontoCobrado: c.MontoCobrado, Motivo: c.Motivo})
	}
	if !nuevo {
		return ErrEnCurso
	}
	ok, motivo := s.pasarela.Cobrar(ctx, c.Clave, pedido.Tarjeta, c.MontoCobrado)
	c.Estado, c.Motivo = EstadoRechazado, motivo
	if ok {
		c.Estado, c.Motivo = EstadoAprobado, ""
	} else {
		// Una tarjeta rechazada no genera ningún cobro, aunque el monto
		// calculado con el cupón se conserve en el pedido original.
		c.MontoCobrado = 0
	}
	if err := s.almacen.Terminar(ctx, c); err != nil {
		return err
	}
	return s.salida.Publicar(ctx, Resuelto{Clave: c.Clave, PlanID: c.PlanID, Estado: c.Estado, MontoCobrado: c.MontoCobrado, Motivo: c.Motivo})
}

func ultimos4(t string) string {
	if len(t) <= 4 {
		return t
	}
	return t[len(t)-4:]
}
