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
	TemaCobroPedido   = "cobro_pedido"
	TemaCobroResuelto = "cobro_resuelto"
)

type Mensaje struct {
	ID     int64
	Tema   string
	Cuerpo string
}

type Atendedor func(context.Context, *sql.Tx, string) error

func Publicar(ctx context.Context, tx *sql.Tx, tema string, cuerpo any) error {
	b, err := json.Marshal(cuerpo)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO cola.mensajes (tema, cuerpo) VALUES ($1, $2)`, tema, string(b))
	return err
}

func Escuchar(ctx context.Context, db *sql.DB, tema string, cada time.Duration, atender Atendedor) {
	ticker := time.NewTicker(cada)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := vuelta(ctx, db, tema, atender); err != nil {
				slog.Error("cola", "tema", tema, "error", err)
			}
		}
	}
}

func vuelta(ctx context.Context, db *sql.DB, tema string, atender Atendedor) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	var m Mensaje
	err = tx.QueryRowContext(ctx, `
		SELECT id, tema, cuerpo FROM cola.mensajes
		WHERE tema = $1 AND procesado_en IS NULL
		ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED`, tema).Scan(&m.ID, &m.Tema, &m.Cuerpo)
	if err == sql.ErrNoRows {
		_ = tx.Rollback()
		return nil
	}
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := atender(ctx, tx, m.Cuerpo); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("atender mensaje %d: %w", m.ID, err)
	}
	_, err = tx.ExecContext(ctx, `UPDATE cola.mensajes SET procesado_en = CURRENT_TIMESTAMP WHERE id = $1`, m.ID)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
