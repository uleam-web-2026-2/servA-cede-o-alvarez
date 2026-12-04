package cobros

import (
	"context"
	"testing"
)

type almacenFalso struct{ cobros map[string]Cobro }

func (a *almacenFalso) Registrar(_ context.Context, c Cobro) (Cobro, bool, error) {
	if previo, ok := a.cobros[c.Clave]; ok {
		return previo, false, nil
	}
	a.cobros[c.Clave] = c
	return c, true, nil
}
func (a *almacenFalso) Terminar(_ context.Context, c Cobro) error            { a.cobros[c.Clave] = c; return nil }
func (a *almacenFalso) Descuento(context.Context, string) (int, bool, error) { return 0, false, nil }

type pasarelaFalsa struct {
	veces    int
	aprobada bool
	motivo   string
}

func (p *pasarelaFalsa) Cobrar(context.Context, string, string, int) (bool, string) {
	p.veces++
	return p.aprobada, p.motivo
}

type salidaFalsa struct{ mensajes []Resuelto }

func (s *salidaFalsa) Publicar(_ context.Context, r Resuelto) error {
	s.mensajes = append(s.mensajes, r)
	return nil
}

func TestMismoPagoDosVecesSeCobraUnaVez(t *testing.T) {
	a := &almacenFalso{cobros: map[string]Cobro{}}
	p := &pasarelaFalsa{aprobada: true}
	out := &salidaFalsa{}
	s := NuevoServicio(a, p, out)
	pedido := Pedido{Clave: "clave-42", PlanID: 42, Monto: 1500, Tarjeta: "4242 4242 4242 4242"}
	if err := s.Procesar(context.Background(), pedido); err != nil {
		t.Fatal(err)
	}
	if err := s.Procesar(context.Background(), pedido); err != nil {
		t.Fatal(err)
	}
	if p.veces != 1 {
		t.Fatalf("se cobró %d veces; tenía que ser una", p.veces)
	}
	if len(out.mensajes) != 2 {
		t.Fatalf("se esperaban dos respuestas idempotentes, hubo %d", len(out.mensajes))
	}
}

func TestPagoRechazadoNoRegistraMontoCobrado(t *testing.T) {
	a := &almacenFalso{cobros: map[string]Cobro{}}
	p := &pasarelaFalsa{motivo: "la tarjeta fue rechazada"}
	out := &salidaFalsa{}
	s := NuevoServicio(a, p, out)
	if err := s.Procesar(context.Background(), Pedido{Clave: "rechazado-1", PlanID: 1, Monto: 3000, Tarjeta: "4000 0000 0000 0002"}); err != nil {
		t.Fatal(err)
	}
	cobro := a.cobros["rechazado-1"]
	if cobro.Estado != EstadoRechazado || cobro.MontoCobrado != 0 {
		t.Fatalf("cobro=%+v; un rechazo no debe registrar monto cobrado", cobro)
	}
	if len(out.mensajes) != 1 || out.mensajes[0].MontoCobrado != 0 {
		t.Fatalf("respuesta=%+v; el resultado rechazado debe llevar monto 0", out.mensajes)
	}
}

func TestCobroCortadoEnProcesandoSeTerminaAlReintentar(t *testing.T) {
	// Pagos se cayó después de registrar el cobro y antes de terminarlo.
	a := &almacenFalso{cobros: map[string]Cobro{
		"cortado-7": {Clave: "cortado-7", PlanID: 7, Monto: 3000, MontoCobrado: 3000, Estado: EstadoProcesando},
	}}
	p := &pasarelaFalsa{aprobada: true}
	out := &salidaFalsa{}
	s := NuevoServicio(a, p, out)
	if err := s.Procesar(context.Background(), Pedido{Clave: "cortado-7", PlanID: 7, Monto: 3000, Tarjeta: "4242 4242 4242 4242"}); err != nil {
		t.Fatalf("el reintento no debe fallar: %v", err)
	}
	if a.cobros["cortado-7"].Estado != EstadoAprobado || p.veces != 1 {
		t.Fatalf("cobro=%+v veces=%d; se esperaba terminarlo con un solo cobro", a.cobros["cortado-7"], p.veces)
	}
	if len(out.mensajes) != 1 || out.mensajes[0].Estado != EstadoAprobado {
		t.Fatalf("respuesta=%+v; se esperaba publicar el resultado", out.mensajes)
	}
}
