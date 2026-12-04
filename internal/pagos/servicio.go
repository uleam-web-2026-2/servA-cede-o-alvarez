package pagos

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/planes"
)

var (
	ErrNoEsDueno      = errors.New("el plan no pertenece a esta cuenta")
	ErrPagoEnCurso    = errors.New("el plan ya tiene un pago pendiente o aprobado")
	ErrNoSePuedePagar = errors.New("el plan todavía no puede pagarse")
)

type Servicio struct {
	repo   Repositorio
	planes *planes.ServicioPlan
	avisos planes.Avisador
}

func NuevoServicio(repo Repositorio, planesServicio *planes.ServicioPlan) *Servicio {
	return &Servicio{repo: repo, planes: planesServicio}
}

func (s *Servicio) AvisarCon(a planes.Avisador) { s.avisos = a }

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
	pedido := PedidoCobro{Clave: clave, PlanID: id, Monto: solicitud.Monto, Cupon: solicitud.Cupon, Tarjeta: strings.TrimSpace(tarjeta)}
	if pedido.Tarjeta == "" {
		return SolicitudPago{}, ErrNoSePuedePagar
	}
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

func (s *Servicio) Resolver(ctx context.Context, resultado CobroResuelto) error {
	solicitud, cambio, err := s.repo.Resolver(ctx, resultado)
	if err != nil || !cambio {
		return err
	}
	if resultado.Estado == EstadoAprobado {
		_, err = s.planes.AplicarPagoAprobado(solicitud.PlanID)
	} else if resultado.Estado == EstadoRechazado && s.avisos != nil {
		if plan, buscarErr := s.planes.Buscar(solicitud.PlanID); buscarErr == nil && plan.Dueno != "" {
			s.avisos.Enviar(plan.Dueno, planes.Aviso{Tipo: "pago_rechazado", ID: plan.ID})
		}
	}
	return err
}
