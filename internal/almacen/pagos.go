package almacen

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/cola"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/pagos"
	"gorm.io/gorm"
)

type PagosGorm struct{ DB *gorm.DB }

var _ pagos.Repositorio = (*PagosGorm)(nil)

func (r *PagosGorm) Pedir(ctx context.Context, solicitud *pagos.SolicitudPago, pedido pagos.PedidoCobro) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(solicitud).Error; err != nil {
			if esErrorPG(err, codigoValorRepetido) {
				// Índice solicitudes_pago_un_pago_activo: ya hay un pago en curso o aprobado.
				return pagos.ErrPagoEnCurso
			}
			return err
		}
		return tx.Exec(`INSERT INTO cola.mensajes (tema, cuerpo) VALUES (?, ?)`, cola.TemaCobroPedido, marshalPedido(pedido)).Error
	})
}

func marshalPedido(p pagos.PedidoCobro) string {
	// Los campos son simples y el servicio valida antes de llegar aquí.
	b, _ := json.Marshal(p)
	return string(b)
}

func (r *PagosGorm) Ultimo(ctx context.Context, planID uint) (pagos.SolicitudPago, error) {
	var v pagos.SolicitudPago
	err := r.DB.WithContext(ctx).Where("plan_id = ?", planID).Order("id DESC").First(&v).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return v, pagos.ErrNoPago
	}
	return v, err
}

func (r *PagosGorm) Pendiente(ctx context.Context, planID uint) (bool, error) {
	var total int64
	err := r.DB.WithContext(ctx).Model(&pagos.SolicitudPago{}).Where("plan_id = ? AND estado IN ?", planID, []string{pagos.EstadoPendiente, pagos.EstadoAprobado}).Count(&total).Error
	return total > 0, err
}

func (r *PagosGorm) Resolver(ctx context.Context, resultado pagos.CobroResuelto) (pagos.SolicitudPago, bool, error) {
	var v pagos.SolicitudPago
	err := r.DB.WithContext(ctx).Where("clave = ?", resultado.Clave).First(&v).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return v, false, pagos.ErrNoPago
	}
	if err != nil || v.Estado != pagos.EstadoPendiente {
		// Ya resuelta: se devuelve tal cual para que el servicio sea idempotente.
		return v, false, err
	}
	v.Estado, v.MontoCobrado, v.Motivo = resultado.Estado, resultado.MontoCobrado, resultado.Motivo
	if err := r.DB.WithContext(ctx).Save(&v).Error; err != nil {
		return v, false, err
	}
	return v, true, nil
}

var _ pagos.Confirmaciones = (*PagosGorm)(nil)

// Registrar guarda un pago que confirma una persona (efectivo): no escribe en la cola.
func (r *PagosGorm) Registrar(ctx context.Context, solicitud *pagos.SolicitudPago) error {
	if err := r.DB.WithContext(ctx).Create(solicitud).Error; err != nil {
		if esErrorPG(err, codigoValorRepetido) {
			return pagos.ErrPagoEnCurso
		}
		return err
	}
	return nil
}

func (r *PagosGorm) PorConfirmar(ctx context.Context, planID uint) (pagos.SolicitudPago, error) {
	var v pagos.SolicitudPago
	err := r.DB.WithContext(ctx).Where("plan_id = ? AND estado = ?", planID, pagos.EstadoPendiente).Order("id DESC").First(&v).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return v, pagos.ErrNoPago
	}
	return v, err
}

// CerrarPendiente cambia el estado solo si el pago sigue pendiente. Con dos
// peticiones a la vez (confirmar y cancelar), solo una cambia la fila.
func (r *PagosGorm) CerrarPendiente(ctx context.Context, id uint, estado string, montoCobrado int) (bool, error) {
	res := r.DB.WithContext(ctx).Model(&pagos.SolicitudPago{}).
		Where("id = ? AND estado = ?", id, pagos.EstadoPendiente).
		Updates(map[string]any{"estado": estado, "monto_cobrado": montoCobrado})
	return res.RowsAffected == 1, res.Error
}

// AnularPendientes anula los pagos por confirmar de un plan cancelado, de cualquier medio.
func (r *PagosGorm) AnularPendientes(ctx context.Context, planID uint) (int64, error) {
	res := r.DB.WithContext(ctx).Model(&pagos.SolicitudPago{}).
		Where("plan_id = ? AND estado = ?", planID, pagos.EstadoPendiente).
		Updates(map[string]any{"estado": pagos.EstadoAnulado})
	return res.RowsAffected, res.Error
}

var _ pagos.AprobacionConComprobante = (*PagosGorm)(nil)

// AprobarConComprobante aprueba el pago DeUna y guarda el comprobante, solo si sigue pendiente.
func (r *PagosGorm) AprobarConComprobante(ctx context.Context, id uint, montoCobrado int, comprobante string) (bool, error) {
	res := r.DB.WithContext(ctx).Model(&pagos.SolicitudPago{}).
		Where("id = ? AND estado = ?", id, pagos.EstadoPendiente).
		Updates(map[string]any{"estado": pagos.EstadoAprobado, "monto_cobrado": montoCobrado, "comprobante": comprobante})
	return res.RowsAffected == 1, res.Error
}
