package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/middleware"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/planes"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/respuesta"
)

func main() {
	reset := flag.Bool("reset", false, "borra las tablas y arranca con la base vacia")
	flag.Parse()

	dsn := "host=localhost port=5432 user=postgres password=Sam@123xd dbname=deficit_calorico sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn))
	if err != nil {
		log.Fatal(err)
	}

	if *reset {
		db.Migrator().DropTable(&planes.Plan{}, &planes.Cliente{})
	}

	if err := db.Debug().AutoMigrate(&planes.Cliente{}, &planes.Plan{}); err != nil {
		log.Fatal(err)
	}

	planes.Sembrar(db)

	r := chi.NewRouter()

	r.Use(middleware.Registro)
	r.Use(middleware.Recuperacion)

	// Chi responde 404 y 405 en texto plano.
	// Los sobrescribimos para mantener nuestra respuesta JSON.

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		respuesta.Error(
			w,
			http.StatusNotFound,
			"ruta_inexistente",
			"la ruta no existe",
		)
	})

	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		respuesta.Error(
			w,
			http.StatusMethodNotAllowed,
			"metodo_no_permitido",
			"el método no está permitido en esta ruta",
		)
	})

	(&planes.Manejador{DB: db}).Rutas(r)

	r.Get("/explotar", func(w http.ResponseWriter, r *http.Request) {
		panic("ruta de prueba para recuperacion")
	})

	log.Println("alimentacion para deficit calorico en :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
