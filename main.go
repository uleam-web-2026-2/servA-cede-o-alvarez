package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/almacen"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/config"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/middleware"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/planes"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/respuesta"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

func main() {
	reset := flag.Bool("reset", false, "borra las tablas y arranca con la base vacia")
	flag.Parse()

	cfg, err := config.Cargar()
	if err != nil {
		log.Fatal(err)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL))
	if err != nil {
		log.Fatal(err)
	}

	if *reset {
		if err := db.Migrator().DropTable(&planes.Plan{}, &planes.Cliente{}); err != nil {
			log.Fatal(err)
		}
	}

	if err := db.AutoMigrate(&planes.Cliente{}, &planes.Plan{}, &sesion.Usuario{}); err != nil {
		log.Fatal(err)
	}

	planes.Sembrar(db)
	if err := sesion.Sembrar(db, cfg.ClaveClienteDemo, cfg.ClaveNutricionistaDemo); err != nil {
		log.Fatal("no se pudieron sembrar los usuarios: ", err)
	}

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

	tokens := sesion.NuevosTokens(cfg.ClaveFirma)
	login := &sesion.Manejador{DB: db, Tokens: tokens}
	r.Post("/login", login.Login)
	repoGorm := &almacen.PlanesGorm{DB: db}
	conexion, err := db.DB()
	if err != nil {
		log.Fatal("no se pudo obtener la conexión para sqlc: ", err)
	}
	repoPlanes := almacen.NuevoPlanesSqlc(repoGorm, conexion)
	servicioPlanes := planes.NuevoServicio(repoPlanes)
	planes.NuevoManejador(servicioPlanes).Rutas(r, tokens)

	r.Get("/explotar", func(w http.ResponseWriter, r *http.Request) {
		panic("ruta de prueba para recuperacion")
	})

	servidor := &http.Server{
		Addr:              ":" + cfg.Puerto,
		Handler:           r,
		ReadHeaderTimeout: cfg.TiempoEspera,
	}

	log.Printf("alimentacion para deficit calorico en :%s", cfg.Puerto)
	log.Fatal(servidor.ListenAndServe())
}
