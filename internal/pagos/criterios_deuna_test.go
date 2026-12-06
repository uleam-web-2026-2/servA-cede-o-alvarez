package pagos

// Cambio del cliente · DeUna (criterios 1, 2, 4 y 5). Reutiliza la caja en
// memoria y los escenarios de criterios_test.go.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

// cajaConComprobante agrega a la caja en memoria la aprobación que guarda el
// número de comprobante, como hace el almacén de PostgreSQL.
type cajaConComprobante struct{ *cajaFalsa }

func (c cajaConComprobante) AprobarConComprobante(_ context.Context, id uint, monto int, comprobante string) (bool, error) {
	for i := range c.pagos {
		if c.pagos[i].ID == id && c.pagos[i].Estado == EstadoPendiente {
			c.pagos[i].Estado, c.pagos[i].MontoCobrado, c.pagos[i].Comprobante = EstadoAprobado, monto, comprobante
			return true, nil
		}
	}
	return false, nil
}

func nuevaCajaDeUna(estadoPlan string) *escenarioCaja {
	e := nuevaCaja(estadoPlan)
	e.pagos.ConfirmarCon(cajaConComprobante{e.caja})
	return e
}

func (e *escenarioCaja) pagarDeUna(t *testing.T) SolicitudPago {
	t.Helper()
	pago, err := e.pagos.PagarCon(ctx, 7, "cliente_demo", PagoNuevo{Medio: MedioDeUna})
	if err != nil {
		t.Fatalf("pagar con DeUna: %v", err)
	}
	return pago
}

func TestCriterio1_DeUnaRespondeUnaReferenciaUnicaYElPlanNoCambia(t *testing.T) {
	e := nuevaCajaDeUna("activo")
	primero := e.pagarDeUna(t)
	if primero.Estado != EstadoPendiente || primero.Medio != MedioDeUna {
		t.Fatalf("pago=%+v; se esperaba un pago DeUna por confirmar", primero)
	}
	if !strings.HasPrefix(primero.Referencia, "NB-7-") || len(primero.Referencia) < 12 {
		t.Fatalf("referencia=%q; se esperaba una referencia del plan 7", primero.Referencia)
	}
	if primero.VenceEn == nil || !primero.VenceEn.Equal(e.reloj.Add(24*time.Hour)) {
		t.Fatalf("vence_en=%v; DeUna vence a las 24 horas", primero.VenceEn)
	}
	if e.repo.planes[7].Estado != "activo" {
		t.Fatalf("estado=%s; el plan no cambia hasta que se confirma", e.repo.planes[7].Estado)
	}
	if len(e.caja.enCola) != 0 {
		t.Fatal("DeUna no pasa por la cola del microservicio de pagos")
	}

	// Otro pago DeUna (después de vencer el primero) lleva otra referencia.
	e.reloj = e.reloj.Add(25 * time.Hour)
	segundo := e.pagarDeUna(t)
	if segundo.Referencia == primero.Referencia {
		t.Fatalf("las dos referencias son %q; cada pago lleva una referencia única", segundo.Referencia)
	}
}

func TestCriterio2_SoloElNutricionistaConfirmaConComprobante(t *testing.T) {
	e := nuevaCajaDeUna("activo")
	r, tokens := routerDeCaja(e)
	if rec := pedir(t, r, tokens, "cliente_demo", sesion.RolCliente, http.MethodPost, "/planes/7/pago", `{"medio":"deuna"}`); rec.Code != http.StatusAccepted {
		t.Fatalf("pagar con DeUna: código=%d cuerpo=%s", rec.Code, rec.Body)
	}

	// El otro rol (cliente) recibe 403, aunque traiga el comprobante.
	if rec := pedir(t, r, tokens, "cliente_demo", sesion.RolCliente, http.MethodPost, "/planes/7/pago/confirmar", `{"comprobante":"0012345678"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("cliente: código=%d; solo el nutricionista confirma", rec.Code)
	}
	// Sin número de comprobante no se confirma una transferencia.
	if rec := pedir(t, r, tokens, "nutricionista_demo", sesion.RolNutricionista, http.MethodPost, "/planes/7/pago/confirmar", `{}`); rec.Code != http.StatusUnprocessableEntity || codigoDeError(rec) != "comprobante_requerido" {
		t.Fatalf("sin comprobante: código=%d cuerpo=%s", rec.Code, rec.Body)
	}
	if e.repo.planes[7].Estado != "activo" {
		t.Fatal("ningún intento fallido cambia el plan")
	}

	rec := pedir(t, r, tokens, "nutricionista_demo", sesion.RolNutricionista, http.MethodPost, "/planes/7/pago/confirmar", `{"comprobante":"0012345678"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("nutricionista: código=%d cuerpo=%s", rec.Code, rec.Body)
	}
	var cuerpo struct {
		Datos SolicitudPago `json:"datos"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &cuerpo)
	if cuerpo.Datos.Estado != EstadoAprobado || cuerpo.Datos.Comprobante != "0012345678" {
		t.Fatalf("pago=%+v; se esperaba aprobado con el comprobante", cuerpo.Datos)
	}
	if e.repo.planes[7].Estado != "pagada" {
		t.Fatalf("estado=%s; al confirmarse el plan pasa a pagada", e.repo.planes[7].Estado)
	}
	if ultimo := e.avisos.enviados[len(e.avisos.enviados)-1]; ultimo.Estado != "pagada" {
		t.Fatalf("aviso=%+v; el dueño recibe el aviso del plan pagado", ultimo)
	}
}

func TestCriterio4_UnPlanPagadoPorCualquierMedioNoSeVuelveAPagar(t *testing.T) {
	pagarCon := map[string]func(t *testing.T, e *escenarioCaja){
		MedioTarjeta: func(t *testing.T, e *escenarioCaja) {
			pago, err := e.pagos.PagarCon(ctx, 7, "cliente_demo", PagoNuevo{Tarjeta: "4242 4242 4242 4242"})
			if err != nil {
				t.Fatal(err)
			}
			if err := e.pagos.Resolver(ctx, CobroResuelto{Clave: pago.Clave, PlanID: 7, Estado: EstadoAprobado, MontoCobrado: 3000}); err != nil {
				t.Fatal(err)
			}
		},
		MedioEfectivo: func(t *testing.T, e *escenarioCaja) {
			e.pagarEfectivo(t)
			if _, err := e.pagos.Confirmar(ctx, 7, nutricionista); err != nil {
				t.Fatal(err)
			}
		},
		MedioDeUna: func(t *testing.T, e *escenarioCaja) {
			e.pagarDeUna(t)
			if _, err := e.pagos.ConfirmarConComprobante(ctx, 7, nutricionista, "0012345678"); err != nil {
				t.Fatal(err)
			}
		},
	}
	for _, medio := range []string{MedioTarjeta, MedioEfectivo, MedioDeUna} {
		t.Run("pagado con "+medio, func(t *testing.T) {
			e := nuevaCajaDeUna("activo")
			pagarCon[medio](t, e)
			if e.repo.planes[7].Estado != "pagada" {
				t.Fatalf("estado=%s; el plan quedó pagado", e.repo.planes[7].Estado)
			}
			for _, otro := range []PagoNuevo{{Medio: MedioTarjeta, Tarjeta: "4242 4242 4242 4242"}, {Medio: MedioEfectivo}, {Medio: MedioDeUna}} {
				if _, err := e.pagos.PagarCon(ctx, 7, "cliente_demo", otro); !errors.Is(err, ErrNoSePuedePagar) {
					t.Fatalf("volver a pagar con %s: error=%v; un plan pagado no se vuelve a pagar", otro.Medio, err)
				}
			}
		})
	}
}

func TestCriterio5_DeUnaSinConfirmarEn24HorasSeVence(t *testing.T) {
	e := nuevaCajaDeUna("activo")
	e.pagarDeUna(t)

	// A las 23 h 59 min sigue por confirmar; a las 24 h se vence, sin esperar.
	e.reloj = e.reloj.Add(24*time.Hour - time.Minute)
	if visto, _ := e.pagos.Ver(ctx, 7, "cliente_demo"); visto.Estado != EstadoPendiente {
		t.Fatalf("estado=%s; antes de las 24 horas el pago sigue pendiente", visto.Estado)
	}
	e.reloj = e.reloj.Add(time.Minute)
	if _, err := e.pagos.ConfirmarConComprobante(ctx, 7, nutricionista, "0012345678"); !errors.Is(err, ErrPagoVencido) {
		t.Fatalf("error=%v; un pago DeUna vencido ya no se confirma", err)
	}
	if visto, _ := e.pagos.Ver(ctx, 7, "cliente_demo"); visto.Estado != EstadoVencido {
		t.Fatalf("estado=%s; el pago debía quedar vencido", visto.Estado)
	}
	if e.repo.planes[7].Estado != "activo" {
		t.Fatalf("estado=%s; un pago vencido no paga el plan", e.repo.planes[7].Estado)
	}

	// Criterio 6: vencido, el plan queda libre para pagarse otra vez.
	if _, err := e.pagos.PagarCon(ctx, 7, "cliente_demo", PagoNuevo{Medio: MedioDeUna}); err != nil {
		t.Fatalf("error=%v; un pago vencido deja el plan libre", err)
	}
}
