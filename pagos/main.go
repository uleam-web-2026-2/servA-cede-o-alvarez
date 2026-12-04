package main

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/pagos/internal/almacen"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/pagos/internal/cobros"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/pagos/internal/cola"
)

//go:embed db/esquema.sql
var esquema embed.FS

// salida publica cobro_resuelto en la misma transacción que marca como
// atendido el cobro_pedido: o pasan las dos cosas o ninguna.
type salida struct{ tx *sql.Tx }

func (s salida) Publicar(ctx context.Context, r cobros.Resuelto) error {
	return cola.Publicar(ctx, s.tx, cola.TemaCobroResuelto, r)
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	dsn := os.Getenv("PAGOS_DATABASE_URL")
	colaURL := os.Getenv("COLA_URL")
	if dsn == "" || colaURL == "" {
		log.Fatal("PAGOS_DATABASE_URL y COLA_URL son obligatorias")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	colaDB, err := sql.Open("pgx", colaURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	defer colaDB.Close()
	esquemaSQL, err := esquema.ReadFile("db/esquema.sql")
	if err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec(string(esquemaSQL)); err != nil {
		log.Fatal(err)
	}

	alm := &almacen.DB{Conn: db}
	go cola.Escuchar(context.Background(), colaDB, cola.TemaCobroPedido, 2*time.Second, func(ctx context.Context, tx *sql.Tx, cuerpo string) error {
		var pedido cobros.Pedido
		if err := json.Unmarshal([]byte(cuerpo), &pedido); err != nil {
			// Un mensaje que no se puede leer nunca se podrá atender: se descarta.
			slog.Warn("mensaje de cobro inválido", "error", err)
			return nil
		}
		return cobros.NuevoServicio(alm, cobros.PasarelaPrueba{}, salida{tx: tx}).Procesar(ctx, pedido)
	})

	http.HandleFunc("/salud", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"estado":"ok"}`))
	})
	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = "8091"
	}
	slog.Info("pagos escuchando", "puerto", puerto)
	log.Fatal(http.ListenAndServe(":"+puerto, nil))
}
