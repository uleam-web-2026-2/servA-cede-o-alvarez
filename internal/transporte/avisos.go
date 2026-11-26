// Package transporte entrega los avisos del servicio por WebSocket.
// El servicio de planes no sabe nada de esto: solo llama a Enviar.
package transporte

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/planes"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/respuesta"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

// Avisos guarda, por cada persona conectada, los canales de sus conexiones
// abiertas. La llave del mapa es el nombre de la cuenta (s.Nombre del token),
// que es lo mismo que guarda planes.Dueno al crear el plan.
type Avisos struct {
	tokens *sesion.Tokens
	origen string

	mu      sync.Mutex
	canales map[string]map[chan planes.Aviso]struct{}
}

var _ planes.Avisador = (*Avisos)(nil)

// NuevosAvisos recibe el origen permitido desde main.go: es el mismo que CORS.
func NuevosAvisos(tokens *sesion.Tokens, origen string) *Avisos {
	return &Avisos{
		tokens:  tokens,
		origen:  origen,
		canales: map[string]map[chan planes.Aviso]struct{}{},
	}
}

// Enviar recorre solo las conexiones de quien. Una persona puede tener varias
// (el celular y la computadora); otra persona del mismo rol no está en esa lista.
func (a *Avisos) Enviar(quien string, av planes.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for c := range a.canales[quien] {
		select {
		case c <- av:
		default: // conexión lenta: se pierde este aviso
		}
	}
}

func (a *Avisos) suscribir(quien string) chan planes.Aviso {
	c := make(chan planes.Aviso, 8)
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.canales[quien] == nil {
		a.canales[quien] = map[chan planes.Aviso]struct{}{}
	}
	a.canales[quien][c] = struct{}{}
	return c
}

func (a *Avisos) desuscribir(quien string, c chan planes.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.canales[quien], c)
	if len(a.canales[quien]) == 0 {
		delete(a.canales, quien)
	}
}

// conectados dice cuántas conexiones abiertas tiene quien (lo usan las pruebas).
func (a *Avisos) conectados(quien string) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.canales[quien])
}

// Conectar atiende GET /ws?token=... Va fuera del guardia porque el navegador
// no deja poner la cabecera Authorization en un WebSocket.
func (a *Avisos) Conectar(w http.ResponseWriter, r *http.Request) {
	// 1. El token, antes de Accept: sin sesión es un 401 normal y no se abre nada.
	s, err := a.tokens.Leer(r.URL.Query().Get("token"))
	if err != nil {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "sin sesión: falta el token o no es válido")
		return
	}

	// 2. El origen: el mismo que CORS. Otro origen recibe 403 desde Accept.
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{a.origen},
	})
	if err != nil {
		return // Accept ya respondió el error (403 si el origen no es el permitido)
	}
	defer conn.CloseNow()

	canal := a.suscribir(s.Nombre)
	defer a.desuscribir(s.Nombre, canal)

	// El cliente no manda nada: CloseRead descarta lo que llegue y cancela ctx
	// cuando la conexión se cierra. context.Background() y no r.Context(), para
	// que ningún plazo de la petición HTTP corte la conexión abierta.
	ctx := conn.CloseRead(context.Background())
	for {
		select {
		case <-ctx.Done():
			return
		case av := <-canal:
			ctxEscritura, cancelar := context.WithTimeout(ctx, 5*time.Second)
			err := wsjson.Write(ctxEscritura, conn, av)
			cancelar()
			if err != nil {
				return
			}
		}
	}
}
