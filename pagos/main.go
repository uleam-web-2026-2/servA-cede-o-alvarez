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
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/pagos/internal/cola"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/pagos/internal/cobros"
)

//go:embed db/esquema.sql
var esquema embed.FS

type salida struct{ tx *sql.Tx }
func (s salida) Publicar(_ context.Context, r cobros.Resuelto) error { return cola.Publicar(s.tx, cola.TemaCobroResuelto, r) }

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	dsn := os.Getenv("PAGOS_DATABASE_URL"); colaURL := os.Getenv("COLA_URL")
	if dsn == "" || colaURL == "" { log.Fatal("DATABASE_URL y COLA_URL son obligatorias") }
	db, err := sql.Open("pgx", dsn); if err != nil { log.Fatal(err) }
	colaDB, err := sql.Open("pgx", colaURL); if err != nil { log.Fatal(err) }
	defer db.Close(); defer colaDB.Close()
	esquemaSQL, _ := esquema.ReadFile("db/esquema.sql")
	if _, err := db.Exec(string(esquemaSQL)); err != nil { log.Fatal(err) }

	alm := &almacen.DB{Conn: db}
	servicio := cobros.NuevoServicio(alm, cobros.PasarelaPrueba{}, nil)
	go cola.Escuchar(context.Background(), colaDB, cola.TemaCobroPedido, 2*time.Second, func(ctx context.Context, tx *sql.Tx, cuerpo string) error {
		var pedido cobros.Pedido
		if err := json.Unmarshal([]byte(cuerpo), &pedido); err != nil { slog.Warn("mensaje cobro inválido", "error", err); return nil }
		out := salida{tx: tx}
		servicio = cobros.NuevoServicio(alm, cobros.PasarelaPrueba{}, out)
		return servicio.Procesar(ctx, pedido)
	})

	http.HandleFunc("/salud", func(w http.ResponseWriter, _ *http.Request) { w.Header().Set("Content-Type", "application/json"); _, _ = w.Write([]byte(`{"estado":"ok"}`)) })
	puerto := os.Getenv("PORT"); if puerto == "" { puerto = "8091" }
	log.Fatal(http.ListenAndServe(":"+puerto, nil))
}
