package pagos

import (
	"context"
	"errors"
	"time"
)

const (
	EstadoPendiente    = "pendiente"
	EstadoAprobado     = "aprobado"
	EstadoRechazado    = "rechazado"
	PrecioPlanCentavos = 3000
)

type SolicitudPago struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	PlanID       uint      `gorm:"not null;index" json:"plan_id"`
	Clave        string    `gorm:"not null;uniqueIndex" json:"-"`
	Monto        int       `gorm:"not null" json:"monto"`
	Cupon        string    `gorm:"not null;default:''" json:"cupon"`
	Estado       string    `gorm:"not null" json:"estado"`
	MontoCobrado int       `gorm:"not null;default:0" json:"monto_cobrado"`
	Motivo       string    `gorm:"not null;default:''" json:"motivo"`
	Creado       time.Time `gorm:"autoCreateTime" json:"creado"`
}

func (SolicitudPago) TableName() string { return "solicitudes_pago" }

type PedidoCobro struct {
	Clave   string `json:"clave"`
	PlanID  uint   `json:"plan_id"`
	Monto   int    `json:"monto"`
	Cupon   string `json:"cupon"`
	Tarjeta string `json:"tarjeta"`
}

type CobroResuelto struct {
	Clave        string `json:"clave"`
	PlanID       uint   `json:"plan_id"`
	Estado       string `json:"estado"`
	MontoCobrado int    `json:"monto_cobrado"`
	Motivo       string `json:"motivo"`
}

type PagoNuevo struct {
	Tarjeta string `json:"tarjeta"`
	Cupon   string `json:"cupon"`
}

type Repositorio interface {
	// Pedir guarda la solicitud y el mensaje cobro_pedido en una transacción.
	// Devuelve ErrPagoEnCurso si el plan ya tiene un pago pendiente o aprobado.
	Pedir(context.Context, *SolicitudPago, PedidoCobro) error
	Ultimo(context.Context, uint) (SolicitudPago, error)
	Pendiente(context.Context, uint) (bool, error)
	// Resolver busca la solicitud por clave y, si sigue pendiente, guarda el
	// resultado. cambio=false si ya estaba resuelta (mensaje repetido).
	// ErrNoPago si la clave no existe.
	Resolver(context.Context, CobroResuelto) (solicitud SolicitudPago, cambio bool, err error)
}

// TarjetasDePrueba son las únicas que se aceptan (enunciado del Hito 3). La
// clave es el número sin espacios; el valor, cómo lo espera la pasarela.
var TarjetasDePrueba = map[string]string{
	"4242424242424242": "4242 4242 4242 4242", // se aprueba
	"4000000000000002": "4000 0000 0000 0002", // se rechaza
}

var ErrNoPago = errors.New("no existe un pago para este plan")
