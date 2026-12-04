package pagos

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"strings"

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
	repo   Repositorio
	planes *planes.ServicioPlan
	avisos planes.Avisador
	embudo Embudo
}

func NuevoServicio(repo Repositorio, planesServicio *planes.ServicioPlan) *Servicio {
	return &Servicio{repo: repo, planes: planesServicio}
}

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
	solicitud := SolicitudPago{PlanID: id, Clave: clave, Monto: PrecioPlanCentavos, Cupon: strings.ToUpper(strings.TrimSpace(cupon)), Estado: EstadoPendiente}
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
	return s.repo.Ultimo(ctx, id)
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
