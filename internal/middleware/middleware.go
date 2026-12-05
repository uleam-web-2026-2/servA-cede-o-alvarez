package middleware

import (
	"bufio"
	"errors"
	"log"
	"net"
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

// Hijack deja que el WebSocket tome la conexión: sin esto, websocket.Accept
// no puede pasar de HTTP a WebSocket a través de Registro. El 101 ya quedó
// anotado en WriteHeader, así que el registro lo muestra al cerrar.
func (g *grabador) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	h, ok := g.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("el ResponseWriter no permite Hijack")
	}
	return h.Hijack()
}

// Unwrap permite a http.ResponseController llegar al ResponseWriter original.
// Flush deja pasar el envío por partes: el servidor MCP responde con eventos
// (text/event-stream) que tienen que salir sin esperar al final.
func (g *grabador) Flush() {
	if f, ok := g.ResponseWriter.(http.Flusher); ok {
		if !g.escrito {
			g.WriteHeader(http.StatusOK)
		}
		f.Flush()
	}
}

func (g *grabador) Unwrap() http.ResponseWriter {
	return g.ResponseWriter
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
