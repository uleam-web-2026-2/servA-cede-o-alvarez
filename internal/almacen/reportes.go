package almacen

import (
	"context"

	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/reportes"
)

// ReportesGorm hace las consultas de los reportes. Todas son parametrizadas:
// ningún valor se pega al texto del SQL.
type ReportesGorm struct{ DB *gorm.DB }

var _ reportes.Repositorio = (*ReportesGorm)(nil)

func (r *ReportesGorm) ContarPlanesPorEstado(ctx context.Context) ([]reportes.EstadoCantidad, error) {
	var filas []reportes.EstadoCantidad
	err := r.DB.WithContext(ctx).Raw(`SELECT estado, count(*) AS cantidad FROM planes GROUP BY estado`).Scan(&filas).Error
	return filas, err
}

func (r *ReportesGorm) PlanesConEstado(ctx context.Context, estado string) ([]reportes.PlanResumen, error) {
	var filas []reportes.PlanResumen
	err := r.DB.WithContext(ctx).Raw(`SELECT id, nombre, calorias_diarias, estado, creado, usuario_cliente_id
		FROM planes WHERE estado = ? ORDER BY creado DESC, id DESC`, estado).Scan(&filas).Error
	return filas, err
}

func (r *ReportesGorm) PlanesDeCliente(ctx context.Context, usuarioID uint) ([]reportes.PlanResumen, error) {
	var filas []reportes.PlanResumen
	err := r.DB.WithContext(ctx).Raw(`SELECT id, nombre, calorias_diarias, estado, creado, usuario_cliente_id
		FROM planes WHERE usuario_cliente_id = ? ORDER BY creado DESC, id DESC`, usuarioID).Scan(&filas).Error
	return filas, err
}

func (r *ReportesGorm) Cliente(ctx context.Context, usuarioID uint) (reportes.Cliente, error) {
	var c reportes.Cliente
	res := r.DB.WithContext(ctx).Raw(`SELECT id, nombre, correo FROM usuarios WHERE id = ? AND rol = 'cliente'`, usuarioID).Scan(&c)
	if res.Error != nil {
		return c, res.Error
	}
	if res.RowsAffected == 0 {
		return c, reportes.ErrNoExiste
	}
	return c, nil
}

func (r *ReportesGorm) AlimentosMasConsumidos(ctx context.Context, limite int) ([]reportes.AlimentoConsumido, error) {
	var filas []reportes.AlimentoConsumido
	err := r.DB.WithContext(ctx).Raw(`
		SELECT a.id AS alimento_id, a.nombre,
		       count(*) AS veces,
		       coalesce(sum(c.cantidad_g), 0) AS gramos_totales,
		       count(DISTINCT c.usuario_id) AS clientes
		FROM consumos c
		JOIN alimentos a ON a.id = c.alimento_id
		GROUP BY a.id, a.nombre
		ORDER BY veces DESC, gramos_totales DESC, a.nombre
		LIMIT ?`, limite).Scan(&filas).Error
	return filas, err
}

func (r *ReportesGorm) EmbudoPorOrigen(ctx context.Context) ([]reportes.OrigenEmbudo, error) {
	var filas []reportes.OrigenEmbudo
	err := r.DB.WithContext(ctx).Raw(`
		SELECT origen, count(*) AS registrados, count(completado_en) AS pagaron_con_cupon
		FROM eventos_embudo
		GROUP BY origen
		ORDER BY registrados DESC, origen`).Scan(&filas).Error
	return filas, err
}
