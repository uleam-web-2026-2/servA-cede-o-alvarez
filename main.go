package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/almacen"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/asistente"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/cola"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/config"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/herramientas"
	appmiddleware "github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/middleware"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/modelos"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/pagos"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/planes"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/registro"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/reportes"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/reportesgql"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/respuesta"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/seguimiento"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/transporte"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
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

	if *reset && cfg.AutoMigrate {
		if err := db.Migrator().DropTable(seguimiento.ModelosParaBorrar()...); err != nil {
			log.Fatal(err)
		}
		if err := db.Migrator().DropTable(&planes.Plan{}, &planes.Cliente{}); err != nil {
			log.Fatal(err)
		}
	}

	if cfg.AutoMigrate {
		if err := db.AutoMigrate(&planes.Cliente{}, &planes.Plan{}, &sesion.Usuario{}); err != nil {
			log.Fatal(err)
		}
		if err := db.AutoMigrate(seguimiento.Modelos()...); err != nil {
			log.Fatal(err)
		}
		if err := db.AutoMigrate(&pagos.SolicitudPago{}); err != nil {
			log.Fatal(err)
		}
	}

	planes.Sembrar(db)
	if err := sesion.Sembrar(db, cfg.ClaveClienteDemo, cfg.ClaveClienteDosDemo, cfg.ClaveNutricionistaDemo); err != nil {
		log.Fatal("no se pudieron sembrar los usuarios: ", err)
	}
	if err := seguimiento.Sembrar(db); err != nil {
		log.Fatal("no se pudo sembrar el modelo de seguimiento: ", err)
	}

	r := chi.NewRouter()

	// CORS debe ejecutarse antes del guardia para responder las peticiones
	// OPTIONS del navegador sin exigir un token.
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{cfg.OrigenFront},
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         300,
	}))
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(appmiddleware.Registro)
	r.Use(appmiddleware.Recuperacion)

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
	r.With(httprate.LimitBy(5, time.Minute, porIP)).Post("/login", login.Login)
	servicioRegistro := registro.NuevoServicio(&almacen.RegistroGorm{DB: db}, tokens)
	r.With(httprate.LimitBy(5, time.Minute, porIP)).Post("/registro", (&registro.Manejador{Servicio: servicioRegistro}).Registrar)
	r.Get("/salud", func(w http.ResponseWriter, _ *http.Request) {
		respuesta.Exito(w, http.StatusOK, map[string]string{"estado": "ok"})
	})
	repoGorm := &almacen.PlanesGorm{DB: db}
	conexion, err := db.DB()
	if err != nil {
		log.Fatal("no se pudo obtener la conexión para sqlc: ", err)
	}
	repoPlanes := almacen.NuevoPlanesSqlc(repoGorm, conexion)
	servicioPlanes := planes.NuevoServicio(repoPlanes)
	// Los avisos: el servicio le avisa al dueño cuando cambia su plan, y al rol
	// que administra (nutricionista) cuando llega un plan nuevo.
	avisos := transporte.NuevosAvisos(tokens, cfg.OrigenFront, sesion.RolNutricionista)
	servicioPlanes.AvisarCon(avisos)
	planes.NuevoManejador(servicioPlanes).Rutas(r, tokens)
	repoPagos := &almacen.PagosGorm{DB: db}
	servicioPagos := pagos.NuevoServicio(repoPagos, servicioPlanes)
	servicioPagos.AvisarCon(avisos)
	servicioPagos.AnotarEmbudoEn(&almacen.EmbudoGorm{DB: db})
	// Cambio del cliente: pago en efectivo confirmado por el nutricionista, y
	// al cancelar un plan se anulan sus pagos por confirmar.
	servicioPagos.ConfirmarCon(repoPagos)
	servicioPlanes.AnularPagosCon(repoPagos)
	pagos.NuevoManejador(servicioPagos).Rutas(r, tokens)
	repoSeguimiento := &seguimiento.RepositorioGorm{DB: db}
	servicioSeguimiento := seguimiento.NuevoServicio(repoSeguimiento)
	seguimiento.NuevoManejador(servicioSeguimiento).Rutas(r, tokens)

	// IA: main.go es el único lugar que conoce a la vez el negocio y los
	// adaptadores. PROVEEDOR_IA elige gemini o groq; el negocio no cambia.
	modelo, err := modelos.Elegir(os.Getenv)
	if err != nil {
		log.Fatal("configuración de la IA: ", err)
	}
	catalogo := func() ([]asistente.Alimento, error) {
		alimentos, err := servicioSeguimiento.Alimentos()
		lista := make([]asistente.Alimento, 0, len(alimentos))
		for _, a := range alimentos {
			lista = append(lista, asistente.Alimento{ID: a.ID, Nombre: a.Nombre, PorcionBaseG: a.PorcionBaseG})
		}
		return lista, err
	}
	ayudante := asistente.Nuevo(modelo, catalogo, cfg.TiempoIA)
	(&transporte.Asistente{Asistente: ayudante, Limite: cfg.LimiteIA}).Rutas(r, tokens)

	// Reportes por GraphQL: solo el nutricionista, con límite de profundidad.
	repoReportes := &almacen.ReportesGorm{DB: db}
	servicioReportes := reportes.NuevoServicio(repoReportes)
	// Cambio del cliente: los reportes distinguen el medio de pago.
	servicioReportes.ContarPagosCon(repoReportes)
	reportesgql.Rutas(r, tokens, servicioReportes)

	// MCP: otra puerta al mismo servicio de planes, con el mismo token. Va en
	// el mismo programa que la API: así lo que hace la IA dispara el mismo
	// aviso por WebSocket.
	r.Handle("/mcp", herramientas.Manejador(herramientas.Nuevo(servicioPlanes), tokens))
	r.Get("/ws", avisos.Conectar) // fuera del guardia: el token va en la dirección
	go cola.Escuchar(context.Background(), conexion, cola.TemaCobroResuelto, 2*time.Second,
		func(ctx context.Context, _ *sql.Tx, cuerpo string) error {
			var resultado pagos.CobroResuelto
			if err := json.Unmarshal([]byte(cuerpo), &resultado); err != nil {
				return nil
			}
			return servicioPagos.Resolver(ctx, resultado)
		})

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

func porIP(r *http.Request) (string, error) {
	ip := middleware.GetClientIP(r.Context())
	return httprate.CanonicalizeIP(ip), nil
}
