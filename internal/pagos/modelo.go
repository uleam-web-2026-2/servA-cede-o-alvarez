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

	// EstadoVencido: nadie confirmó el pago a tiempo. EstadoAnulado: el plan se
	// canceló mientras el pago estaba por confirmar. Ninguno de los dos ocupa el
	// plan: se puede pagar otra vez.
	EstadoVencido = "vencido"
	EstadoAnulado = "anulado"

	// Medios de pago. La tarjeta la resuelve el microservicio de pagos; el
	// efectivo lo confirma el nutricionista en el local, sin comprobante; DeUna
	// lo confirma el nutricionista con el número de comprobante de la transferencia.
	MedioTarjeta  = "tarjeta"
	MedioEfectivo = "efectivo"
	MedioDeUna    = "deuna"

	// VigenciaEfectivo: si nadie confirma el pago en efectivo en 2 horas, se vence.
	VigenciaEfectivo = 2 * time.Hour
	// VigenciaDeUna: si nadie confirma la transferencia en 24 horas, se vence.
	VigenciaDeUna = 24 * time.Hour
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
	// Medio: tarjeta o efectivo. VenceEn: hasta cuándo se puede confirmar un
	// pago que confirma una persona; la tarjeta no vence (nil).
	Medio   string     `gorm:"not null;default:'tarjeta'" json:"medio"`
	VenceEn *time.Time `json:"vence_en,omitempty"`
	// Referencia: el código que la persona escribe al transferir con DeUna.
	// Comprobante: el número con que el nutricionista confirma esa transferencia.
	Referencia  string `gorm:"not null;default:''" json:"referencia,omitempty"`
	Comprobante string `gorm:"not null;default:''" json:"comprobante,omitempty"`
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
	// Medio: "tarjeta" (por defecto), "efectivo" o "deuna". Solo la tarjeta lleva tarjeta.
	Medio   string `json:"medio"`
	Tarjeta string `json:"tarjeta"`
	Cupon   string `json:"cupon"`
}

// Confirmaciones es lo que el servicio necesita para los pagos que confirma una
// persona y para vencer o anular pagos por confirmar. Va aparte de Repositorio
// para no cambiar esa interfaz.
type Confirmaciones interface {
	// Registrar guarda una solicitud sin mensaje a la cola (el efectivo no pasa
	// por el microservicio). Devuelve ErrPagoEnCurso si el plan ya tiene un pago
	// pendiente o aprobado.
	Registrar(context.Context, *SolicitudPago) error
	// PorConfirmar devuelve el pago pendiente del plan, o ErrNoPago si no hay.
	PorConfirmar(ctx context.Context, planID uint) (SolicitudPago, error)
	// CerrarPendiente pasa el pago al estado indicado solo si sigue pendiente.
	// Devuelve false si ya no lo estaba (lo anularon, venció o ya se confirmó).
	CerrarPendiente(ctx context.Context, id uint, estado string, montoCobrado int) (bool, error)
	// AnularPendientes anula los pagos por confirmar del plan, de cualquier medio.
	AnularPendientes(ctx context.Context, planID uint) (int64, error)
}

// AprobacionConComprobante aprueba un pago DeUna guardando el número de
// comprobante, solo si sigue pendiente. La implementa el almacén de pagos.
type AprobacionConComprobante interface {
	AprobarConComprobante(ctx context.Context, id uint, montoCobrado int, comprobante string) (bool, error)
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

var (
	// ErrPagoAnulado: el plan se canceló con el pago por confirmar; ese pago ya no vale (409).
	ErrPagoAnulado = errors.New("el pago fue anulado porque el plan se canceló")
	// ErrPagoVencido: nadie lo confirmó a tiempo; el plan puede pagarse otra vez (409).
	ErrPagoVencido = errors.New("el pago venció sin confirmarse; el plan puede pagarse otra vez")
	// ErrPagoYaConfirmado: el pago ya estaba aprobado (409).
	ErrPagoYaConfirmado = errors.New("el pago ya estaba confirmado")
	// ErrSeConfirmaSolo: un pago con tarjeta lo resuelve la pasarela, no una persona (409).
	ErrSeConfirmaSolo = errors.New("un pago con tarjeta se confirma solo, por la pasarela")
	// ErrMedioNoPermitido: el medio de pago no existe (422).
	ErrMedioNoPermitido = errors.New("el medio de pago debe ser tarjeta, efectivo o deuna")
	// ErrFaltaComprobante: DeUna se confirma con el número de comprobante (422).
	ErrFaltaComprobante = errors.New("indique el número de comprobante de la transferencia (de 4 a 40 letras o números)")
)
