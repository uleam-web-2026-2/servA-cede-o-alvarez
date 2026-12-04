package pagos

import (
	"context"
	"errors"
	"testing"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/planes"
)

// planesFalsos guarda los planes en memoria para probar pagos sin base de datos.
type planesFalsos struct{ planes map[uint]planes.Plan }

func (f *planesFalsos) Crear(*planes.Plan) error                  { return nil }
func (f *planesFalsos) PerfilIDPorCuenta(string) (uint, error)    { return 1, nil }
func (f *planesFalsos) PerfilPorID(uint) (planes.Perfil, error)   { return planes.Perfil{}, nil }
func (f *planesFalsos) ClienteExiste(uint) bool                   { return true }
func (f *planesFalsos) Listar(string) ([]planes.Plan, error)      { return nil, nil }
func (f *planesFalsos) ListarClientes() ([]planes.Cliente, error) { return nil, nil }
func (f *planesFalsos) Borrar(uint) (int64, error)                { return 1, nil }
func (f *planesFalsos) Guardar(p *planes.Plan) error              { f.planes[p.ID] = *p; return nil }
func (f *planesFalsos) Buscar(id uint) (planes.Plan, error) {
	p, ok := f.planes[id]
	if !ok {
		return planes.Plan{}, planes.ErrNoExiste
	}
	return p, nil
}

type pagosFalsos struct {
	pedidos   []PedidoCobro
	enCurso   bool
	resuelta  *SolicitudPago
	resueltas int
}

func (r *pagosFalsos) Pedir(_ context.Context, s *SolicitudPago, p PedidoCobro) error {
	if r.enCurso {
		return ErrPagoEnCurso
	}
	r.pedidos = append(r.pedidos, p)
	s.ID = uint(len(r.pedidos))
	return nil
}
func (r *pagosFalsos) Ultimo(context.Context, uint) (SolicitudPago, error) {
	return SolicitudPago{}, ErrNoPago
}
func (r *pagosFalsos) Pendiente(context.Context, uint) (bool, error) { return false, nil }
func (r *pagosFalsos) Resolver(context.Context, CobroResuelto) (SolicitudPago, bool, error) {
	r.resueltas++
	if r.resuelta == nil {
		return SolicitudPago{}, false, ErrNoPago
	}
	return *r.resuelta, false, nil
}

func nuevoEscenario(estadoPlan string) (*Servicio, *planesFalsos, *pagosFalsos) {
	pf := &planesFalsos{planes: map[uint]planes.Plan{
		7: {ID: 7, Nombre: "Plan semanal", Estado: estadoPlan, Dueno: "cliente_demo"},
	}}
	rp := &pagosFalsos{}
	return NuevoServicio(rp, planes.NuevoServicio(pf)), pf, rp
}

func TestSoloAceptaTarjetasDePrueba(t *testing.T) {
	s, _, rp := nuevoEscenario("activo")
	_, err := s.Pagar(context.Background(), 7, "cliente_demo", "5500 0000 0000 0004", "")
	if !errors.Is(err, ErrTarjetaNoPermitida) {
		t.Fatalf("error=%v; se esperaba ErrTarjetaNoPermitida", err)
	}
	if len(rp.pedidos) != 0 {
		t.Fatal("una tarjeta que no es de prueba no debe guardarse ni viajar por la cola")
	}

	if _, err := s.Pagar(context.Background(), 7, "cliente_demo", "4242-4242-4242-4242", " bienvenida10 "); err != nil {
		t.Fatal(err)
	}
	if len(rp.pedidos) != 1 || rp.pedidos[0].Tarjeta != "4242 4242 4242 4242" || rp.pedidos[0].Cupon != "BIENVENIDA10" {
		t.Fatalf("pedido=%+v; se esperaba la tarjeta de prueba normalizada y el cupón en mayúsculas", rp.pedidos)
	}
}

func TestDosPagosALaVezSoloUnoPasa(t *testing.T) {
	s, _, rp := nuevoEscenario("activo")
	rp.enCurso = true // el índice único de la base rechazó el segundo insert
	if _, err := s.Pagar(context.Background(), 7, "cliente_demo", "4242 4242 4242 4242", ""); !errors.Is(err, ErrPagoEnCurso) {
		t.Fatalf("error=%v; se esperaba ErrPagoEnCurso", err)
	}
}

func TestAprobadoRepetidoTerminaDeMarcarElPlan(t *testing.T) {
	// Un intento anterior guardó «aprobado» pero se cortó antes de marcar el plan.
	s, pf, rp := nuevoEscenario("activo")
	rp.resuelta = &SolicitudPago{ID: 1, PlanID: 7, Estado: EstadoAprobado, MontoCobrado: 2700}
	if err := s.Resolver(context.Background(), CobroResuelto{Clave: "c-1", PlanID: 7, Estado: EstadoAprobado, MontoCobrado: 2700}); err != nil {
		t.Fatal(err)
	}
	if pf.planes[7].Estado != "pagada" {
		t.Fatalf("estado=%s; el mensaje repetido debe terminar de marcar el plan como pagada", pf.planes[7].Estado)
	}
	// Repetirlo otra vez no cambia nada ni falla.
	if err := s.Resolver(context.Background(), CobroResuelto{Clave: "c-1", PlanID: 7, Estado: EstadoAprobado, MontoCobrado: 2700}); err != nil {
		t.Fatal(err)
	}
}

type embudoFalso struct{ cuenta, cupon string }

func (e *embudoFalso) CompletarConCupon(_ context.Context, cuenta, cupon string) error {
	e.cuenta, e.cupon = cuenta, cupon
	return nil
}

func TestPagoConCuponCompletaElEmbudo(t *testing.T) {
	s, _, rp := nuevoEscenario("activo")
	embudo := &embudoFalso{}
	s.AnotarEmbudoEn(embudo)
	rp.resuelta = &SolicitudPago{ID: 1, PlanID: 7, Estado: EstadoAprobado, Monto: 3000, MontoCobrado: 2700, Cupon: "BIENVENIDA10"}
	if err := s.Resolver(context.Background(), CobroResuelto{Clave: "c-1", PlanID: 7, Estado: EstadoAprobado, MontoCobrado: 2700}); err != nil {
		t.Fatal(err)
	}
	if embudo.cuenta != "cliente_demo" || embudo.cupon != "BIENVENIDA10" {
		t.Fatalf("embudo=%+v; el dueño del plan completó la operación con el cupón", embudo)
	}
}

func TestCuponQueNoBajoElMontoNoCompletaElEmbudo(t *testing.T) {
	s, _, rp := nuevoEscenario("activo")
	embudo := &embudoFalso{}
	s.AnotarEmbudoEn(embudo)
	rp.resuelta = &SolicitudPago{ID: 1, PlanID: 7, Estado: EstadoAprobado, Monto: 3000, MontoCobrado: 3000, Cupon: "INVENTADO"}
	if err := s.Resolver(context.Background(), CobroResuelto{Clave: "c-1", PlanID: 7, Estado: EstadoAprobado, MontoCobrado: 3000}); err != nil {
		t.Fatal(err)
	}
	if embudo.cuenta != "" {
		t.Fatal("un cupón que pagos no aplicó no cuenta para el embudo")
	}
}

func TestPagoAprobadoDeUnPlanFinalizadoNoTrabaLaCola(t *testing.T) {
	s, pf, rp := nuevoEscenario("finalizado")
	rp.resuelta = &SolicitudPago{ID: 1, PlanID: 7, Estado: EstadoAprobado}
	if err := s.Resolver(context.Background(), CobroResuelto{Clave: "c-1", PlanID: 7, Estado: EstadoAprobado}); err != nil {
		t.Fatalf("error=%v; un error que reintentar no arregla no debe devolverse a la cola", err)
	}
	if pf.planes[7].Estado != "finalizado" {
		t.Fatal("el plan finalizado no debe cambiar de estado")
	}
}

func TestResultadoDesconocidoSeDescarta(t *testing.T) {
	s, _, rp := nuevoEscenario("activo")
	if err := s.Resolver(context.Background(), CobroResuelto{Clave: "c-1", PlanID: 7, Estado: "procesando"}); err != nil {
		t.Fatal(err)
	}
	if rp.resueltas != 0 {
		t.Fatal("un estado que no es aprobado ni rechazado no debe guardarse")
	}
}
