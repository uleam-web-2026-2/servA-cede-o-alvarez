package pagos

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/planes"
)

var (
	ErrNoEsDueno      = errors.New("el plan no pertenece a esta cuenta")
	ErrPagoEnCurso    = errors.New("el plan ya tiene un pago pendiente o aprobado")
	ErrNoSePuedePagar = errors.New("el plan todavía no puede pagarse")
	// ErrTarjetaNoPermitida: solo se aceptan las dos tarjetas de prueba. Así
	// nunca se guarda ni viaja por la cola el número de una tarjeta real.
	ErrTarjetaNoPermitida = errors.New("solo se aceptan las tarjetas de prueba 4242 4242 4242 4242 y 4000 0000 0000 0002")
)

// tarjetaDePrueba devuelve la tarjeta normalizada si es una de las de prueba.
func tarjetaDePrueba(tarjeta string) (string, bool) {
	limpia := strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(tarjeta))
	normal, ok := TarjetasDePrueba[limpia]
	return normal, ok
}

// Embudo anota en la tabla de eventos que la persona pagó usando el cupón.
type Embudo interface {
	CompletarConCupon(ctx context.Context, cuenta, cupon string) error
}

type Servicio struct {
	repo           Repositorio
	planes         *planes.ServicioPlan
	avisos         planes.Avisador
	embudo         Embudo
	confirmaciones Confirmaciones
	// ahora es el reloj del servicio. Las pruebas lo adelantan para comprobar
	// el vencimiento sin esperar horas.
	ahora func() time.Time
}

func NuevoServicio(repo Repositorio, planesServicio *planes.ServicioPlan) *Servicio {
	return &Servicio{repo: repo, planes: planesServicio, ahora: time.Now}
}

// ConfirmarCon conecta los pagos que confirma una persona (efectivo) y la
// anulación o el vencimiento de pagos por confirmar. Sin llamarla, solo hay
// pago con tarjeta, como antes.
func (s *Servicio) ConfirmarCon(c Confirmaciones) { s.confirmaciones = c }

// UsarReloj cambia el reloj del servicio (las pruebas lo adelantan).
func (s *Servicio) UsarReloj(ahora func() time.Time) { s.ahora = ahora }

func (s *Servicio) AvisarCon(a planes.Avisador) { s.avisos = a }

// AnotarEmbudoEn conecta el servicio con la tabla de eventos del embudo.
func (s *Servicio) AnotarEmbudoEn(e Embudo) { s.embudo = e }

func claveNueva() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *Servicio) Pagar(ctx context.Context, id uint, quien, tarjeta, cupon string) (SolicitudPago, error) {
	plan, err := s.planes.BuscarPara(planes.Visor{Cuenta: quien}, id)
	if err != nil {
		return SolicitudPago{}, ErrNoEsDueno
	}
	if plan.Estado != "activo" {
		return SolicitudPago{}, ErrNoSePuedePagar
	}
	tarjetaNormal, ok := tarjetaDePrueba(tarjeta)
	if !ok {
		return SolicitudPago{}, ErrTarjetaNoPermitida
	}
	ocupado, err := s.repo.Pendiente(ctx, id)
	if err != nil {
		return SolicitudPago{}, err
	}
	if ocupado {
		return SolicitudPago{}, ErrPagoEnCurso
	}
	clave, err := claveNueva()
	if err != nil {
		return SolicitudPago{}, err
	}
	solicitud := SolicitudPago{PlanID: id, Clave: clave, Monto: PrecioPlanCentavos, Cupon: strings.ToUpper(strings.TrimSpace(cupon)), Estado: EstadoPendiente, Medio: MedioTarjeta}
	pedido := PedidoCobro{Clave: clave, PlanID: id, Monto: solicitud.Monto, Cupon: solicitud.Cupon, Tarjeta: tarjetaNormal}
	// Si otro pago del mismo plan entra a la vez, el índice único de la base
	// hace fallar este insert y Pedir devuelve ErrPagoEnCurso.
	if err := s.repo.Pedir(ctx, &solicitud, pedido); err != nil {
		return SolicitudPago{}, err
	}
	return solicitud, nil
}

func (s *Servicio) Ver(ctx context.Context, id uint, quien string) (SolicitudPago, error) {
	if _, err := s.planes.BuscarPara(planes.Visor{Cuenta: quien}, id); err != nil {
		return SolicitudPago{}, ErrNoEsDueno
	}
	// Si el pago por confirmar ya pasó su hora, se muestra vencido.
	if err := s.vencerSiCorresponde(ctx, id); err != nil {
		return SolicitudPago{}, err
	}
	return s.repo.Ultimo(ctx, id)
}

// PagarCon elige el medio de pago. Sin medio, es tarjeta, como antes.
// Antes de aceptar un pago nuevo, vence el pago por confirmar que ya pasó su
// hora: así un pago vencido deja el plan libre para pagarse otra vez.
func (s *Servicio) PagarCon(ctx context.Context, id uint, quien string, p PagoNuevo) (SolicitudPago, error) {
	medio := strings.ToLower(strings.TrimSpace(p.Medio))
	if medio != "" && medio != MedioTarjeta && medio != MedioEfectivo {
		return SolicitudPago{}, ErrMedioNoPermitido
	}
	if err := s.vencerSiCorresponde(ctx, id); err != nil {
		return SolicitudPago{}, err
	}
	if medio == MedioEfectivo {
		return s.pagarEfectivo(ctx, id, quien)
	}
	return s.Pagar(ctx, id, quien, p.Tarjeta, p.Cupon)
}

// pagarEfectivo deja el pago por confirmar: el cliente paga en el local y el
// nutricionista lo confirma sin comprobante. No pasa por la cola ni por el
// microservicio de pagos. El cupón de bienvenida lo aplica la pasarela en el
// pago con tarjeta; en el local se cobra el precio completo.
func (s *Servicio) pagarEfectivo(ctx context.Context, id uint, quien string) (SolicitudPago, error) {
	if s.confirmaciones == nil {
		return SolicitudPago{}, ErrMedioNoPermitido
	}
	plan, err := s.planes.BuscarPara(planes.Visor{Cuenta: quien}, id)
	if err != nil {
		return SolicitudPago{}, ErrNoEsDueno
	}
	if plan.Estado != "activo" {
		return SolicitudPago{}, ErrNoSePuedePagar
	}
	ocupado, err := s.repo.Pendiente(ctx, id)
	if err != nil {
		return SolicitudPago{}, err
	}
	if ocupado {
		return SolicitudPago{}, ErrPagoEnCurso
	}
	clave, err := claveNueva()
	if err != nil {
		return SolicitudPago{}, err
	}
	vence := s.ahora().Add(VigenciaEfectivo)
	solicitud := SolicitudPago{PlanID: id, Clave: clave, Monto: PrecioPlanCentavos, Estado: EstadoPendiente, Medio: MedioEfectivo, VenceEn: &vence}
	if err := s.confirmaciones.Registrar(ctx, &solicitud); err != nil {
		return SolicitudPago{}, err
	}
	return solicitud, nil
}

// vencerSiCorresponde marca como vencido el pago por confirmar del plan si ya
// pasó su hora. La decisión se toma aquí, con el reloj del servicio.
func (s *Servicio) vencerSiCorresponde(ctx context.Context, id uint) error {
	if s.confirmaciones == nil {
		return nil
	}
	pendiente, err := s.confirmaciones.PorConfirmar(ctx, id)
	if errors.Is(err, ErrNoPago) {
		return nil
	}
	if err != nil {
		return err
	}
	if !s.vencio(pendiente) {
		return nil
	}
	_, err = s.confirmaciones.CerrarPendiente(ctx, pendiente.ID, EstadoVencido, 0)
	return err
}

func (s *Servicio) vencio(p SolicitudPago) bool {
	return p.VenceEn != nil && !s.ahora().Before(*p.VenceEn)
}

// Confirmar lo hace el nutricionista en el local: el pago en efectivo no lleva
// comprobante. Si el plan se canceló con el pago por confirmar, o el pago
// venció, el pago ya no vale y se responde ErrPagoAnulado o ErrPagoVencido.
func (s *Servicio) Confirmar(ctx context.Context, id uint, v planes.Visor) (SolicitudPago, error) {
	if !v.VeTodo {
		return SolicitudPago{}, fmt.Errorf("%w: solo el nutricionista confirma un pago", planes.ErrSinPermiso)
	}
	if s.confirmaciones == nil {
		return SolicitudPago{}, ErrNoPago
	}
	plan, err := s.planes.Buscar(id)
	if err != nil {
		return SolicitudPago{}, err
	}
	pendiente, err := s.confirmaciones.PorConfirmar(ctx, id)
	if errors.Is(err, ErrNoPago) {
		return SolicitudPago{}, s.porQueNoHayPendiente(ctx, id)
	}
	if err != nil {
		return SolicitudPago{}, err
	}
	if pendiente.Medio != MedioEfectivo {
		return SolicitudPago{}, ErrSeConfirmaSolo
	}
	if plan.Estado == "cancelado" {
		// Defensa: si la anulación no alcanzó a guardarse, se hace ahora.
		if _, err := s.confirmaciones.CerrarPendiente(ctx, pendiente.ID, EstadoAnulado, 0); err != nil {
			return SolicitudPago{}, err
		}
		return SolicitudPago{}, ErrPagoAnulado
	}
	if s.vencio(pendiente) {
		if _, err := s.confirmaciones.CerrarPendiente(ctx, pendiente.ID, EstadoVencido, 0); err != nil {
			return SolicitudPago{}, err
		}
		return SolicitudPago{}, ErrPagoVencido
	}
	// Solo cambia si sigue pendiente: si otra petición lo anuló o lo venció
	// entre la lectura y aquí, no se aprueba.
	cambio, err := s.confirmaciones.CerrarPendiente(ctx, pendiente.ID, EstadoAprobado, pendiente.Monto)
	if err != nil {
		return SolicitudPago{}, err
	}
	if !cambio {
		return SolicitudPago{}, s.porQueNoHayPendiente(ctx, id)
	}
	// Igual que con tarjeta: el plan pasa a pagada y el dueño recibe el aviso.
	if _, err := s.planes.AplicarPagoAprobado(id); err != nil {
		return SolicitudPago{}, err
	}
	pendiente.Estado, pendiente.MontoCobrado = EstadoAprobado, pendiente.Monto
	return pendiente, nil
}

// porQueNoHayPendiente traduce el último pago del plan al error que corresponde.
func (s *Servicio) porQueNoHayPendiente(ctx context.Context, id uint) error {
	ultimo, err := s.repo.Ultimo(ctx, id)
	if err != nil {
		return err
	}
	switch ultimo.Estado {
	case EstadoAnulado:
		return ErrPagoAnulado
	case EstadoVencido:
		return ErrPagoVencido
	case EstadoAprobado:
		return ErrPagoYaConfirmado
	}
	return ErrNoPago
}

// Resolver atiende cobro_resuelto. Es idempotente: si el mensaje se repite o
// un intento anterior guardó el resultado pero no alcanzó a marcar el plan, se
// vuelve a aplicar el pago aprobado (AplicarPagoAprobado no hace nada si el
// plan ya está pagado). Solo devuelve error cuando vale la pena reintentar.
func (s *Servicio) Resolver(ctx context.Context, resultado CobroResuelto) error {
	if resultado.Estado != EstadoAprobado && resultado.Estado != EstadoRechazado {
		slog.Warn("cobro_resuelto con un estado desconocido", "estado", resultado.Estado, "plan_id", resultado.PlanID)
		return nil
	}
	solicitud, cambio, err := s.repo.Resolver(ctx, resultado)
	if errors.Is(err, ErrNoPago) {
		slog.Warn("cobro_resuelto sin solicitud", "plan_id", resultado.PlanID)
		return nil
	}
	if err != nil {
		return err
	}
	switch solicitud.Estado {
	case EstadoAprobado:
		plan, err := s.planes.AplicarPagoAprobado(solicitud.PlanID)
		if errors.Is(err, planes.ErrNoExiste) || errors.Is(err, planes.ErrNoPuedeQuedarPagado) {
			// Reintentar no lo arreglaría: el pago queda aprobado y se deja constancia.
			slog.Warn("pago aprobado que no pudo marcar el plan", "plan_id", solicitud.PlanID, "error", err)
			return nil
		}
		if err != nil {
			return err
		}
		// El cupón contó si el monto bajó: pagos lo aplicó. Es el último paso del embudo.
		if s.embudo != nil && solicitud.Cupon != "" && solicitud.MontoCobrado < solicitud.Monto && plan.Dueno != "" {
			return s.embudo.CompletarConCupon(ctx, plan.Dueno, solicitud.Cupon)
		}
		return nil
	case EstadoRechazado:
		if cambio && s.avisos != nil {
			if plan, buscarErr := s.planes.Buscar(solicitud.PlanID); buscarErr == nil && plan.Dueno != "" {
				s.avisos.Enviar(plan.Dueno, planes.Aviso{Tipo: "pago_rechazado", ID: plan.ID})
			}
		}
	}
	return nil
}
