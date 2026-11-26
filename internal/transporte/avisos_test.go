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
	avisos := NuevosAvisos(tokens, origenPrueba, sesion.RolNutricionista)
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

// leerAviso espera un aviso en conn hasta plazo; ok=false si no llegó nada.
func leerAviso(conn *websocket.Conn, plazo time.Duration) (planes.Aviso, bool) {
	ctx, cancelar := context.WithTimeout(context.Background(), plazo)
	defer cancelar()
	var av planes.Aviso
	return av, wsjson.Read(ctx, conn, &av) == nil
}

func TestRetoAvisaALosQueAdministran(t *testing.T) {
	avisos, tokens, direccion := servidorDePrueba(t)

	conexiones := map[string]*websocket.Conn{}
	for _, u := range []struct {
		id          uint
		nombre, rol string
	}{
		{2, "nutricionista_demo", sesion.RolNutricionista},
		{4, "nutricionista_dos", sesion.RolNutricionista},
		{1, "cliente_demo", sesion.RolCliente},
		{3, "cliente_dos_demo", sesion.RolCliente},
	} {
		conn, _, err := conectar(t, direccion, tokenDe(t, tokens, u.id, u.nombre, u.rol), origenPrueba)
		if err != nil {
			t.Fatalf("%s no pudo conectarse: %v", u.nombre, err)
		}
		defer conn.CloseNow()
		conexiones[u.nombre] = conn
		esperarConectado(t, avisos, u.nombre, 1)
	}

	// cliente_demo crea el plan 21: el servicio pide avisar a la administración.
	avisos.AvisarAdministracion(planes.Aviso{Tipo: "plan_nuevo", ID: 21, Estado: "solicitado"}, "cliente_demo")

	for _, nombre := range []string{"nutricionista_demo", "nutricionista_dos"} {
		av, ok := leerAviso(conexiones[nombre], time.Second)
		if !ok {
			t.Fatalf("a %s no le llegó el aviso de plan nuevo", nombre)
		}
		if av.Tipo != "plan_nuevo" || av.ID != 21 {
			t.Fatalf("%s recibió un aviso inesperado: %+v", nombre, av)
		}
	}
	for _, nombre := range []string{"cliente_demo", "cliente_dos_demo"} {
		if av, ok := leerAviso(conexiones[nombre], 500*time.Millisecond); ok {
			t.Fatalf("a %s (rol cliente) le llegó un aviso de administración: %+v", nombre, av)
		}
	}
}

func TestRetoNoAvisaAQuienCreoElPlan(t *testing.T) {
	avisos, tokens, direccion := servidorDePrueba(t)

	creador, _, err := conectar(t, direccion, tokenDe(t, tokens, 2, "nutricionista_demo", sesion.RolNutricionista), origenPrueba)
	if err != nil {
		t.Fatal(err)
	}
	defer creador.CloseNow()
	colega, _, err := conectar(t, direccion, tokenDe(t, tokens, 4, "nutricionista_dos", sesion.RolNutricionista), origenPrueba)
	if err != nil {
		t.Fatal(err)
	}
	defer colega.CloseNow()
	esperarConectado(t, avisos, "nutricionista_demo", 1)
	esperarConectado(t, avisos, "nutricionista_dos", 1)

	// Esta vez el plan lo crea un nutricionista: él no recibe su propio aviso.
	avisos.AvisarAdministracion(planes.Aviso{Tipo: "plan_nuevo", ID: 22, Estado: "solicitado"}, "nutricionista_demo")

	if _, ok := leerAviso(colega, time.Second); !ok {
		t.Fatal("al otro nutricionista no le llegó el aviso")
	}
	if av, ok := leerAviso(creador, 500*time.Millisecond); ok {
		t.Fatalf("a quien creó el plan le llegó su propio aviso: %+v", av)
	}
}

func TestRetoLosAvisosDelDuenoSiguenSiendoSoloSuyos(t *testing.T) {
	avisos, tokens, direccion := servidorDePrueba(t)

	nutri, _, err := conectar(t, direccion, tokenDe(t, tokens, 2, "nutricionista_demo", sesion.RolNutricionista), origenPrueba)
	if err != nil {
		t.Fatal(err)
	}
	defer nutri.CloseNow()
	dueno, _, err := conectar(t, direccion, tokenDe(t, tokens, 1, "cliente_demo", sesion.RolCliente), origenPrueba)
	if err != nil {
		t.Fatal(err)
	}
	defer dueno.CloseNow()
	esperarConectado(t, avisos, "nutricionista_demo", 1)
	esperarConectado(t, avisos, "cliente_demo", 1)

	avisos.Enviar("cliente_demo", planes.Aviso{Tipo: "estado_cambiado", ID: 21, Estado: "en_revision"})

	if _, ok := leerAviso(dueno, time.Second); !ok {
		t.Fatal("al dueño no le llegó su aviso")
	}
	if av, ok := leerAviso(nutri, 500*time.Millisecond); ok {
		t.Fatalf("el aviso del dueño le llegó al nutricionista: %+v", av)
	}
}
