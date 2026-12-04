package cola

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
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

// MaxPorVuelta limita cuántos mensajes se atienden en cada vuelta del ticker.
const MaxPorVuelta = 20

// Escuchar revisa la cola cada cierto tiempo y atiende los mensajes del tema.
// Un mensaje que falla no detiene a los demás: se anota el intento y se vuelve
// a probar más tarde (ver Reintentar), mientras la cola sigue con el resto.
func Escuchar(ctx context.Context, db *sql.DB, tema string, cada time.Duration, atender Atendedor) {
	ticker := time.NewTicker(cada)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for range MaxPorVuelta {
				hubo, err := vuelta(ctx, db, tema, atender)
				if err != nil {
					slog.Error("cola", "tema", tema, "error", err)
				}
				if !hubo {
					break
				}
			}
		}
	}
}

// EsperaReintento crece con cada intento fallido, hasta un máximo de 30 s.
func EsperaReintento(intentos int) time.Duration {
	espera := time.Duration(intentos) * 2 * time.Second
	if espera > 30*time.Second {
		espera = 30 * time.Second
	}
	return espera
}

// vuelta atiende un mensaje. hubo=false cuando no quedan mensajes listos.
func vuelta(ctx context.Context, db *sql.DB, tema string, atender Atendedor) (hubo bool, err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	var m Mensaje
	var intentos int
	err = tx.QueryRowContext(ctx, `
		SELECT id, tema, cuerpo, intentos FROM cola.mensajes
		WHERE tema = $1 AND procesado_en IS NULL
		  AND (siguiente_intento IS NULL OR siguiente_intento <= CURRENT_TIMESTAMP)
		ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED`, tema).Scan(&m.ID, &m.Tema, &m.Cuerpo, &intentos)
	if errors.Is(err, sql.ErrNoRows) {
		_ = tx.Rollback()
		return false, nil
	}
	if err != nil {
		_ = tx.Rollback()
		return false, err
	}
	if errAtender := atender(ctx, tx, m.Cuerpo); errAtender != nil {
		_ = tx.Rollback()
		if errAnotar := Reintentar(ctx, db, m.ID, intentos+1, errAtender); errAnotar != nil {
			return true, fmt.Errorf("anotar reintento del mensaje %d: %w", m.ID, errAnotar)
		}
		return true, fmt.Errorf("atender mensaje %d (intento %d): %w", m.ID, intentos+1, errAtender)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE cola.mensajes SET procesado_en = CURRENT_TIMESTAMP, ultimo_error = '' WHERE id = $1`, m.ID); err != nil {
		_ = tx.Rollback()
		return true, err
	}
	return true, tx.Commit()
}

// Reintentar deja el mensaje pendiente, con su error, para volver a probarlo más tarde.
func Reintentar(ctx context.Context, db *sql.DB, id int64, intentos int, causa error) error {
	_, err := db.ExecContext(ctx, `
		UPDATE cola.mensajes
		SET intentos = $2, ultimo_error = $3,
		    siguiente_intento = CURRENT_TIMESTAMP + make_interval(secs => $4)
		WHERE id = $1`, id, intentos, causa.Error(), EsperaReintento(intentos).Seconds())
	return err
}
