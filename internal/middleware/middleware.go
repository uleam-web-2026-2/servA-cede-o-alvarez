package middleware

import (
	"log"
	"net/http"
	"time"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/respuesta"
)

type grabador struct {
	http.ResponseWriter
	estado  int
	escrito bool
}

func (g *grabador) WriteHeader(codigo int) {
	if g.escrito {
		return
	}

	g.estado = codigo
	g.escrito = true
	g.ResponseWriter.WriteHeader(codigo)
}

func (g *grabador) Write(datos []byte) (int, error) {
	if !g.escrito {
		g.WriteHeader(http.StatusOK)
	}

	return g.ResponseWriter.Write(datos)
}

func Registro(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		g := &grabador{ResponseWriter: w, estado: http.StatusOK}

		next.ServeHTTP(g, r)

		log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, g.estado, time.Since(inicio))
	})
}

func Recuperacion(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				log.Printf("PANICO en %s %s: %v", r.Method, r.URL.Path, p)
				respuesta.Error(
					w,
					http.StatusInternalServerError,
					"error_interno",
					"ocurrio un error inesperado",
				)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
