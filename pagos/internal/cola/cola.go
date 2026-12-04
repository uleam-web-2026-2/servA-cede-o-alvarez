package cola

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"
)

const (
	TemaCobroPedido = "cobro_pedido"
	TemaCobroResuelto = "cobro_resuelto"
)

type Atendedor func(context.Context, *sql.Tx, string) error

func Publicar(tx *sql.Tx, tema string, cuerpo any) error {
	b, err := json.Marshal(cuerpo); if err != nil { return err }
	_, err = tx.Exec(`INSERT INTO cola.mensajes (tema, cuerpo) VALUES ($1, $2)`, tema, string(b))
	return err
}

func Escuchar(ctx context.Context, db *sql.DB, tema string, cada time.Duration, atender Atendedor) {
	t := time.NewTicker(cada); defer t.Stop()
	for { select {
	case <-ctx.Done(): return
	case <-t.C:
		if err := vuelta(ctx, db, tema, atender); err != nil { slog.Error("cola", "tema", tema, "error", err) }
	} }
}

func vuelta(ctx context.Context, db *sql.DB, tema string, atender Atendedor) error {
	tx, err := db.BeginTx(ctx, nil); if err != nil { return err }
	var id int64; var cuerpo string
	err = tx.QueryRowContext(ctx, `SELECT id, cuerpo FROM cola.mensajes WHERE tema=$1 AND procesado_en IS NULL ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED`, tema).Scan(&id, &cuerpo)
	if err == sql.ErrNoRows { _ = tx.Rollback(); return nil }
	if err != nil { _ = tx.Rollback(); return err }
	if err := atender(ctx, tx, cuerpo); err != nil { _ = tx.Rollback(); return fmt.Errorf("mensaje %d: %w", id, err) }
	if _, err := tx.ExecContext(ctx, `UPDATE cola.mensajes SET procesado_en=CURRENT_TIMESTAMP WHERE id=$1`, id); err != nil { _ = tx.Rollback(); return err }
	return tx.Commit()
}
