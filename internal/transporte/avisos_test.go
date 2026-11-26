package transporte

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/planes"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

const origenPrueba = "http://localhost:5173"

// servidorDePrueba levanta la ruta /ws de verdad, en un puerto libre.
func servidorDePrueba(t *testing.T) (*Avisos, *sesion.Tokens, string) {
	t.Helper()
	tokens := sesion.NuevosTokens("secreto-solo-para-pruebas")
	avisos := NuevosAvisos(tokens, origenPrueba)
	r := chi.NewRouter()
	r.Get("/ws", avisos.Conectar)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return avisos, tokens, "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"
}

func tokenDe(t *testing.T, tokens *sesion.Tokens, id uint, nombre, rol string) string {
	t.Helper()
	token, err := tokens.Emitir(sesion.Usuario{ID: id, Nombre: nombre, Rol: rol})
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func conectar(t *testing.T, direccion, token, origen string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	if token != "" {
		direccion += "?token=" + url.QueryEscape(token)
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelar()
	return websocket.Dial(ctx, direccion, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{origen}},
	})
}

// esperarConectado espera a que el servidor registre la conexión de quien:
// Dial vuelve apenas termina el saludo, un poco antes de que Conectar suscriba.
func esperarConectado(t *testing.T, a *Avisos, quien string, cuantas int) {
	t.Helper()
	limite := time.Now().Add(time.Second)
	for a.conectados(quien) < cuantas {
		if time.Now().After(limite) {
			t.Fatalf("%s no quedó conectado", quien)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestWebSocketSinTokenResponde401(t *testing.T) {
	_, _, direccion := servidorDePrueba(t)

	conn, resp, err := conectar(t, direccion, "", origenPrueba)
	if err == nil {
		conn.CloseNow()
		t.Fatal("se abrió la conexión sin token")
	}
	if resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401; respuesta: %v, error: %v", resp, err)
	}
}

func TestWebSocketDesdeOtroOrigenResponde403(t *testing.T) {
	_, tokens, direccion := servidorDePrueba(t)
	token := tokenDe(t, tokens, 1, "cliente_demo", sesion.RolCliente)

	conn, resp, err := conectar(t, direccion, token, "http://malo.example")
	if err == nil {
		conn.CloseNow()
		t.Fatal("se abrió la conexión desde un origen no permitido")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("se esperaba 403; respuesta: %v, error: %v", resp, err)
	}
}

func TestElAvisoLlegaSoloAlDueno(t *testing.T) {
	avisos, tokens, direccion := servidorDePrueba(t)

	dueno, _, err := conectar(t, direccion, tokenDe(t, tokens, 1, "cliente_demo", sesion.RolCliente), origenPrueba)
	if err != nil {
		t.Fatalf("cliente_demo no pudo conectarse: %v", err)
	}
	defer dueno.CloseNow()
	otro, _, err := conectar(t, direccion, tokenDe(t, tokens, 3, "cliente_dos_demo", sesion.RolCliente), origenPrueba)
	if err != nil {
		t.Fatalf("cliente_dos_demo no pudo conectarse: %v", err)
	}
	defer otro.CloseNow()
	esperarConectado(t, avisos, "cliente_demo", 1)
	esperarConectado(t, avisos, "cliente_dos_demo", 1)

	avisos.Enviar("cliente_demo", planes.Aviso{Tipo: "estado_cambiado", ID: 12, Estado: "en_revision"})

	ctx, cancelar := context.WithTimeout(context.Background(), time.Second)
	defer cancelar()
	var recibido planes.Aviso
	if err := wsjson.Read(ctx, dueno, &recibido); err != nil {
		t.Fatalf("al dueño no le llegó el aviso: %v", err)
	}
	if recibido.Tipo != "estado_cambiado" || recibido.ID != 12 {
		t.Fatalf("aviso inesperado: %+v", recibido)
	}

	// Al otro cliente no le debe llegar nada en medio segundo.
	ctxOtro, cancelarOtro := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancelarOtro()
	var ajeno planes.Aviso
	if err := wsjson.Read(ctxOtro, otro, &ajeno); err == nil {
		t.Fatalf("a cliente_dos_demo le llegó un aviso que no es suyo: %+v", ajeno)
	}
}
