package pagos

// Cambio del cliente · Criterios 8 (pago en efectivo en el local) y 9
// (cancelar con el pago por confirmar). Usan planesFalsos de servicio_test.go
// y una caja de pagos en memoria que se comporta como la tabla solicitudes_pago.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/planes"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

// cajaFalsa guarda los pagos en memoria con las mismas reglas que la base:
// a lo sumo un pago pendiente o aprobado por plan, y CerrarPendiente solo
// cambia un pago que sigue pendiente.
type cajaFalsa struct {
	pagos   []SolicitudPago
	enCola  []PedidoCobro
	creados int
}

func (c *cajaFalsa) ocupado(planID uint) bool {
	for _, p := range c.pagos {
		if p.PlanID == planID && (p.Estado == EstadoPendiente || p.Estado == EstadoAprobado) {
			return true
		}
	}
	return false
}

func (c *cajaFalsa) guardar(s *SolicitudPago) error {
	if c.ocupado(s.PlanID) {
		return ErrPagoEnCurso
	}
	c.creados++
	s.ID = uint(c.creados)
	c.pagos = append(c.pagos, *s)
	return nil
}

func (c *cajaFalsa) Pedir(_ context.Context, s *SolicitudPago, p PedidoCobro) error {
	if err := c.guardar(s); err != nil {
		return err
	}
	c.enCola = append(c.enCola, p)
	return nil
}

func (c *cajaFalsa) Registrar(_ context.Context, s *SolicitudPago) error { return c.guardar(s) }

func (c *cajaFalsa) Ultimo(_ context.Context, planID uint) (SolicitudPago, error) {
	for i := len(c.pagos) - 1; i >= 0; i-- {
		if c.pagos[i].PlanID == planID {
			return c.pagos[i], nil
		}
	}
	return SolicitudPago{}, ErrNoPago
}

func (c *cajaFalsa) Pendiente(_ context.Context, planID uint) (bool, error) {
	return c.ocupado(planID), nil
}

func (c *cajaFalsa) Resolver(_ context.Context, r CobroResuelto) (SolicitudPago, bool, error) {
	for i := range c.pagos {
		if c.pagos[i].Clave != r.Clave {
			continue
		}
		if c.pagos[i].Estado != EstadoPendiente {
			return c.pagos[i], false, nil
		}
		c.pagos[i].Estado, c.pagos[i].MontoCobrado = r.Estado, r.MontoCobrado
		return c.pagos[i], true, nil
	}
	return SolicitudPago{}, false, ErrNoPago
}

func (c *cajaFalsa) PorConfirmar(_ context.Context, planID uint) (SolicitudPago, error) {
	for i := len(c.pagos) - 1; i >= 0; i-- {
		if c.pagos[i].PlanID == planID && c.pagos[i].Estado == EstadoPendiente {
			return c.pagos[i], nil
		}
	}
	return SolicitudPago{}, ErrNoPago
}

func (c *cajaFalsa) CerrarPendiente(_ context.Context, id uint, estado string, monto int) (bool, error) {
	for i := range c.pagos {
		if c.pagos[i].ID == id && c.pagos[i].Estado == EstadoPendiente {
			c.pagos[i].Estado, c.pagos[i].MontoCobrado = estado, monto
			return true, nil
		}
	}
	return false, nil
}

func (c *cajaFalsa) AnularPendientes(_ context.Context, planID uint) (int64, error) {
	var n int64
	for i := range c.pagos {
		if c.pagos[i].PlanID == planID && c.pagos[i].Estado == EstadoPendiente {
			c.pagos[i].Estado = EstadoAnulado
			n++
		}
	}
	return n, nil
}

// avisosFalsos anota los avisos que le llegan al dueño del plan.
type avisosFalsos struct{ enviados []planes.Aviso }

func (a *avisosFalsos) Enviar(_ string, av planes.Aviso)          { a.enviados = append(a.enviados, av) }
func (a *avisosFalsos) AvisarAdministracion(planes.Aviso, string) {}

type escenarioCaja struct {
	pagos  *Servicio
	planes *planes.ServicioPlan
	repo   *planesFalsos
	caja   *cajaFalsa
	avisos *avisosFalsos
	reloj  time.Time
}

// nuevaCaja arma el plan 7 de cliente_demo en el estado indicado, con un reloj
// que la prueba puede adelantar.
func nuevaCaja(estadoPlan string) *escenarioCaja {
	e := &escenarioCaja{
		repo: &planesFalsos{planes: map[uint]planes.Plan{
			7: {ID: 7, Nombre: "Plan semanal", Estado: estadoPlan, Dueno: "cliente_demo"},
		}},
		caja:   &cajaFalsa{},
		avisos: &avisosFalsos{},
		reloj:  time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC),
	}
	e.planes = planes.NuevoServicio(e.repo)
	e.planes.AvisarCon(e.avisos)
	e.planes.AnularPagosCon(e.caja)
	e.pagos = NuevoServicio(e.caja, e.planes)
	e.pagos.ConfirmarCon(e.caja)
	e.pagos.UsarReloj(func() time.Time { return e.reloj })
	return e
}

var (
	nutricionista = planes.Visor{Cuenta: "nutricionista_demo", VeTodo: true}
	duenoDelPlan  = planes.Visor{Cuenta: "cliente_demo"}
	ctx           = context.Background()
)

func (e *escenarioCaja) pagarEfectivo(t *testing.T) SolicitudPago {
	t.Helper()
	pago, err := e.pagos.PagarCon(ctx, 7, "cliente_demo", PagoNuevo{Medio: MedioEfectivo})
	if err != nil {
		t.Fatalf("pagar en efectivo: %v", err)
	}
	return pago
}

func TestCriterio8_ElNutricionistaConfirmaElEfectivoSinComprobante(t *testing.T) {
	e := nuevaCaja("activo")
	pago := e.pagarEfectivo(t)
	if pago.Estado != EstadoPendiente || pago.Medio != MedioEfectivo {
		t.Fatalf("pago=%+v; se esperaba un pago en efectivo por confirmar", pago)
	}
	if pago.VenceEn == nil || !pago.VenceEn.Equal(e.reloj.Add(2*time.Hour)) {
		t.Fatalf("vence_en=%v; el pago en efectivo vence a las 2 horas", pago.VenceEn)
	}
	if len(e.caja.enCola) != 0 {
		t.Fatal("el efectivo no debe mandar nada a la cola del microservicio de pagos")
	}
	if e.repo.planes[7].Estado != "activo" {
		t.Fatalf("estado=%s; el plan no cambia hasta que se confirma el pago", e.repo.planes[7].Estado)
	}

	confirmado, err := e.pagos.Confirmar(ctx, 7, nutricionista)
	if err != nil {
		t.Fatalf("confirmar sin comprobante: %v", err)
	}
	if confirmado.Estado != EstadoAprobado || confirmado.MontoCobrado != PrecioPlanCentavos {
		t.Fatalf("pago=%+v; se esperaba aprobado por el precio completo", confirmado)
	}
	if e.repo.planes[7].Estado != "pagada" {
		t.Fatalf("estado=%s; al confirmarse el plan pasa a pagada, igual que con tarjeta", e.repo.planes[7].Estado)
	}
	if len(e.avisos.enviados) == 0 || e.avisos.enviados[len(e.avisos.enviados)-1].Estado != "pagada" {
		t.Fatalf("avisos=%+v; el dueño debe recibir el aviso del plan pagado", e.avisos.enviados)
	}
}

func TestCriterio8_SoloElNutricionistaConfirmaElEfectivo(t *testing.T) {
	e := nuevaCaja("activo")
	e.pagarEfectivo(t)
	if _, err := e.pagos.Confirmar(ctx, 7, duenoDelPlan); !errors.Is(err, planes.ErrSinPermiso) {
		t.Fatalf("error=%v; el cliente no puede confirmar su propio pago", err)
	}
	if e.repo.planes[7].Estado != "activo" {
		t.Fatal("un intento sin permiso no cambia el plan")
	}
}

func TestCriterio8_SinConfirmarEnDosHorasSeVence(t *testing.T) {
	e := nuevaCaja("activo")
	e.pagarEfectivo(t)

	// Un minuto antes de las 2 horas, el pago sigue por confirmar.
	e.reloj = e.reloj.Add(2*time.Hour - time.Minute)
	if visto, _ := e.pagos.Ver(ctx, 7, "cliente_demo"); visto.Estado != EstadoPendiente {
		t.Fatalf("estado=%s; antes de las 2 horas el pago sigue pendiente", visto.Estado)
	}

	// A las 2 horas exactas se vence, sin esperar 2 horas de verdad.
	e.reloj = e.reloj.Add(time.Minute)
	if _, err := e.pagos.Confirmar(ctx, 7, nutricionista); !errors.Is(err, ErrPagoVencido) {
		t.Fatalf("error=%v; confirmar un pago vencido debe fallar", err)
	}
	if visto, _ := e.pagos.Ver(ctx, 7, "cliente_demo"); visto.Estado != EstadoVencido {
		t.Fatalf("estado=%s; el pago debía quedar vencido", visto.Estado)
	}
	if e.repo.planes[7].Estado != "activo" {
		t.Fatalf("estado=%s; un pago vencido no paga el plan", e.repo.planes[7].Estado)
	}
}

func TestCriterio8_PagadoEnEfectivoNoSeVuelveAPagar(t *testing.T) {
	e := nuevaCaja("activo")
	e.pagarEfectivo(t)
	if _, err := e.pagos.Confirmar(ctx, 7, nutricionista); err != nil {
		t.Fatal(err)
	}
	for _, otro := range []PagoNuevo{{Medio: MedioEfectivo}, {Medio: MedioTarjeta, Tarjeta: "4242 4242 4242 4242"}} {
		if _, err := e.pagos.PagarCon(ctx, 7, "cliente_demo", otro); !errors.Is(err, ErrNoSePuedePagar) {
			t.Fatalf("medio=%s error=%v; un plan pagado en efectivo no se vuelve a pagar", otro.Medio, err)
		}
	}
	if _, err := e.pagos.Confirmar(ctx, 7, nutricionista); !errors.Is(err, ErrPagoYaConfirmado) {
		t.Fatalf("error=%v; confirmar dos veces no debe aprobar otro pago", err)
	}
}

func TestCriterio8_VencidoQuedaLibreParaPagarseOtraVez(t *testing.T) {
	for _, otraVez := range []PagoNuevo{{Medio: MedioEfectivo}, {Medio: MedioTarjeta, Tarjeta: "4242 4242 4242 4242"}} {
		t.Run(otraVez.Medio, func(t *testing.T) {
			e := nuevaCaja("activo")
			e.pagarEfectivo(t)
			e.reloj = e.reloj.Add(3 * time.Hour)

			// Mientras está por confirmar, un segundo pago choca; vencido, ya no.
			nuevo, err := e.pagos.PagarCon(ctx, 7, "cliente_demo", otraVez)
			if err != nil {
				t.Fatalf("error=%v; un pago vencido deja el plan libre", err)
			}
			if nuevo.Estado != EstadoPendiente || nuevo.Medio != otraVez.Medio {
				t.Fatalf("pago=%+v; se esperaba un pago nuevo por confirmar", nuevo)
			}
			if e.caja.pagos[0].Estado != EstadoVencido {
				t.Fatalf("estado=%s; el primer pago queda vencido", e.caja.pagos[0].Estado)
			}
		})
	}
}

// --- Criterio 9, por HTTP: las rutas reales de planes y de pagos ---

func routerDeCaja(e *escenarioCaja) (http.Handler, *sesion.Tokens) {
	tokens := sesion.NuevosTokens("secreto-solo-para-pruebas")
	r := chi.NewRouter()
	planes.NuevoManejador(e.planes).Rutas(r, tokens)
	NuevoManejador(e.pagos).Rutas(r, tokens)
	return r, tokens
}

func pedir(t *testing.T, r http.Handler, tokens *sesion.Tokens, cuenta, rol, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	t.Helper()
	token, err := tokens.Emitir(sesion.Usuario{ID: 1, Nombre: cuenta, Rol: rol})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func codigoDeError(rec *httptest.ResponseRecorder) string {
	var cuerpo struct {
		Error struct {
			Codigo string `json:"codigo"`
		} `json:"error"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &cuerpo)
	return cuerpo.Error.Codigo
}

func TestCriterio9_CancelarAnulaElPagoYLaConfirmacionResponde409(t *testing.T) {
	e := nuevaCaja("activo")
	r, tokens := routerDeCaja(e)

	if rec := pedir(t, r, tokens, "cliente_demo", sesion.RolCliente, http.MethodPost, "/planes/7/pago", `{"medio":"efectivo"}`); rec.Code != http.StatusAccepted {
		t.Fatalf("pagar en efectivo: código=%d cuerpo=%s", rec.Code, rec.Body)
	}
	if rec := pedir(t, r, tokens, "nutricionista_demo", sesion.RolNutricionista, http.MethodPatch, "/planes/7", `{"Estado":"cancelado"}`); rec.Code != http.StatusOK {
		t.Fatalf("cancelar: código=%d cuerpo=%s", rec.Code, rec.Body)
	}
	if e.caja.pagos[0].Estado != EstadoAnulado {
		t.Fatalf("estado del pago=%s; al cancelar, el pago por confirmar se anula", e.caja.pagos[0].Estado)
	}

	rec := pedir(t, r, tokens, "nutricionista_demo", sesion.RolNutricionista, http.MethodPost, "/planes/7/pago/confirmar", `{}`)
	if rec.Code != http.StatusConflict || codigoDeError(rec) != "pago_anulado" {
		t.Fatalf("confirmar después de cancelar: código=%d cuerpo=%s; se esperaba 409 pago_anulado", rec.Code, rec.Body)
	}
	if e.repo.planes[7].Estado != "cancelado" {
		t.Fatalf("estado=%s; el plan sigue cancelado", e.repo.planes[7].Estado)
	}
}

func TestCriterio9_ConfirmarConElRolClienteResponde403(t *testing.T) {
	e := nuevaCaja("activo")
	r, tokens := routerDeCaja(e)
	pedir(t, r, tokens, "cliente_demo", sesion.RolCliente, http.MethodPost, "/planes/7/pago", `{"medio":"efectivo"}`)
	if rec := pedir(t, r, tokens, "cliente_demo", sesion.RolCliente, http.MethodPost, "/planes/7/pago/confirmar", `{}`); rec.Code != http.StatusForbidden {
		t.Fatalf("código=%d; solo el nutricionista confirma", rec.Code)
	}
}

func TestCriterio9_CancelarAnulaTambienElPagoConTarjeta(t *testing.T) {
	e := nuevaCaja("activo")
	pago, err := e.pagos.PagarCon(ctx, 7, "cliente_demo", PagoNuevo{Tarjeta: "4242 4242 4242 4242"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.planes.CambiarEstadoPor(nutricionista, 7, "cancelado"); err != nil {
		t.Fatalf("cancelar: %v", err)
	}
	if e.caja.pagos[0].Estado != EstadoAnulado {
		t.Fatalf("estado del pago=%s; se anula por cualquier medio", e.caja.pagos[0].Estado)
	}

	// Llega tarde la respuesta de la pasarela: el pago anulado ya no vale.
	if err := e.pagos.Resolver(ctx, CobroResuelto{Clave: pago.Clave, PlanID: 7, Estado: EstadoAprobado, MontoCobrado: 3000}); err != nil {
		t.Fatal(err)
	}
	if e.repo.planes[7].Estado != "cancelado" || e.caja.pagos[0].Estado != EstadoAnulado {
		t.Fatalf("plan=%s pago=%s; el plan sigue cancelado y el pago anulado", e.repo.planes[7].Estado, e.caja.pagos[0].Estado)
	}
}

func TestCriterio9_UnPlanPagadoNoSeCancela(t *testing.T) {
	e := nuevaCaja("pagada")
	if _, err := e.planes.CambiarEstadoPor(nutricionista, 7, "cancelado"); err == nil {
		t.Fatal("un plan ya pagado no se cancela")
	}
}
