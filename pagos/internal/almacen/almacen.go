package almacen

import (
	"context"
	"database/sql"
	"errors"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/pagos/internal/cobros"
)

type DB struct{ Conn *sql.DB }

func (d *DB) Registrar(ctx context.Context, c cobros.Cobro) (cobros.Cobro, bool, error) {
	res, err := d.Conn.ExecContext(ctx, `INSERT INTO cobros (clave,plan_id,monto,cupon,monto_cobrado,tarjeta_final,estado,motivo) VALUES ($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT (clave) DO NOTHING`, c.Clave, c.PlanID, c.Monto, c.Cupon, c.MontoCobrado, c.TarjetaFinal, c.Estado, c.Motivo)
	if err != nil {
		return c, false, err
	}
	var actual cobros.Cobro
	err = d.Conn.QueryRowContext(ctx, `SELECT clave,plan_id,monto,cupon,monto_cobrado,tarjeta_final,estado,motivo FROM cobros WHERE clave=$1`, c.Clave).Scan(&actual.Clave, &actual.PlanID, &actual.Monto, &actual.Cupon, &actual.MontoCobrado, &actual.TarjetaFinal, &actual.Estado, &actual.Motivo)
	if err != nil {
		return c, false, err
	}
	nuevo, err := res.RowsAffected()
	if err != nil {
		return actual, false, err
	}
	return actual, nuevo == 1, nil
}
func (d *DB) Terminar(ctx context.Context, c cobros.Cobro) error {
	_, err := d.Conn.ExecContext(ctx, `UPDATE cobros SET estado=$2,motivo=$3 WHERE clave=$1`, c.Clave, c.Estado, c.Motivo)
	return err
}
func (d *DB) Descuento(ctx context.Context, codigo string) (int, bool, error) {
	var n int
	var activo bool
	err := d.Conn.QueryRowContext(ctx, `SELECT descuento,activo FROM cupones WHERE codigo=$1`, codigo).Scan(&n, &activo)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return n, activo, err
}
