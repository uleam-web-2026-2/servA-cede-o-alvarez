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
	Pedir(context.Context, *SolicitudPago, PedidoCobro) error
	Ultimo(context.Context, uint) (SolicitudPago, error)
	Pendiente(context.Context, uint) (bool, error)
	Resolver(context.Context, CobroResuelto) (SolicitudPago, bool, error)
}

var ErrNoPago = errors.New("no existe un pago para este plan")
