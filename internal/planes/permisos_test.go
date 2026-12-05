package planes

import (
	"errors"
	"testing"
)

func TestSoloElNutricionistaCambiaElEstadoEnElServicio(t *testing.T) {
	repo := planesDeDosClientes()
	s := NuevoServicio(repo)

	_, err := s.CambiarEstadoPor(Visor{Cuenta: "cliente_demo"}, 1, "en_revision")
	if !errors.Is(err, ErrSinPermiso) || repo.planes[1].Estado != "solicitado" {
		t.Fatalf("error=%v estado=%s; un cliente no cambia el estado, por ninguna puerta", err, repo.planes[1].Estado)
	}
	plan, err := s.CambiarEstadoPor(Visor{Cuenta: "nutricionista_demo", VeTodo: true}, 1, "en_revision")
	if err != nil || plan.Estado != "en_revision" || plan.NutricionistaID == nil || *plan.NutricionistaID != 3 {
		t.Fatalf("plan=%+v error=%v; el nutricionista cambia el estado y queda asignado", plan, err)
	}
}

func TestElClienteCreaASuNombreDigaLoQueDigaElPedido(t *testing.T) {
	repo := nuevoRepoFalso()
	s := NuevoServicio(repo)
	ficha := uint(9)
	plan := Plan{Nombre: "Plan semanal", CaloriasDiarias: 1600, Dueno: "otra_persona", ClienteID: &ficha}
	if err := s.CrearPor(Visor{Cuenta: "cliente_demo"}, &plan, 2); err != nil {
		t.Fatal(err)
	}
	if plan.Dueno != "cliente_demo" || plan.ClienteID != nil || plan.UsuarioClienteID == nil || *plan.UsuarioClienteID != 1 {
		t.Fatalf("plan=%+v; el cliente solo crea planes para sí mismo", plan)
	}
}

func TestElNutricionistaCreaParaUnClienteIndicado(t *testing.T) {
	s := NuevoServicio(nuevoRepoFalso())
	nutricionista := Visor{Cuenta: "nutricionista_demo", VeTodo: true}
	sinCliente := Plan{Nombre: "Plan", CaloriasDiarias: 1800}
	if err := s.CrearPor(nutricionista, &sinCliente, 0); !errors.Is(err, ErrFaltaCliente) {
		t.Fatalf("error=%v; se esperaba ErrFaltaCliente", err)
	}
	plan := Plan{Nombre: "Plan personalizado", CaloriasDiarias: 1800}
	if err := s.CrearPor(nutricionista, &plan, 2); err != nil {
		t.Fatal(err)
	}
	if plan.Dueno != "cliente_dos_demo" {
		t.Fatalf("dueño=%q; el plan es del cliente elegido", plan.Dueno)
	}
	malo := Plan{Nombre: " ", CaloriasDiarias: 900}
	if err := s.CrearPor(nutricionista, &malo, 2); !errors.Is(err, ErrDatosPlan) {
		t.Fatalf("error=%v; se esperaba ErrDatosPlan", err)
	}
}
