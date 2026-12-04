package seguimiento

import (
	"errors"
	"testing"
	"time"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

type repositorioFalso struct {
	usuario        Usuario
	sinPerfil      bool
	plan           *PlanAlimenticio
	pidioPerfil    bool
	filtroPlanes   *uint
	consumoCreado  Consumo
	alimentoExiste bool
	comida         *Comida
	detalle        *DetalleComida
	repetido       bool
	exceptoPedido  uint
}

func (r *repositorioFalso) UsuarioPorCuenta(string) (Usuario, error) {
	r.pidioPerfil = true
	if r.sinPerfil {
		return Usuario{}, ErrNoExiste
	}
	return r.usuario, nil
}
func (r *repositorioFalso) UsuarioPorID(id uint) (Usuario, error) {
	if id == r.usuario.ID {
		return r.usuario, nil
	}
	if id == 2 {
		return Usuario{ID: 2, Rol: sesion.RolCliente}, nil
	}
	return Usuario{}, ErrNoExiste
}
func (r *repositorioFalso) ListarUsuarios() ([]Usuario, error)        { return []Usuario{r.usuario}, nil }
func (r *repositorioFalso) ListarObjetivos(*uint) ([]Objetivo, error) { return nil, nil }
func (r *repositorioFalso) BuscarObjetivo(uint) (Objetivo, error)     { return Objetivo{}, ErrNoExiste }
func (r *repositorioFalso) CrearObjetivo(*Objetivo) error             { return nil }
func (r *repositorioFalso) GuardarObjetivo(*Objetivo) error           { return nil }
func (r *repositorioFalso) ListarAlimentos() ([]Alimento, error)      { return nil, nil }
func (r *repositorioFalso) AlimentoExiste(uint) bool                  { return r.alimentoExiste }
func (r *repositorioFalso) ListarPlanes(id *uint) ([]PlanAlimenticio, error) {
	r.filtroPlanes = id
	return nil, nil
}
func (r *repositorioFalso) BuscarPlan(uint) (PlanAlimenticio, error) {
	if r.plan != nil {
		return *r.plan, nil
	}
	return PlanAlimenticio{}, ErrNoExiste
}
func (r *repositorioFalso) ListarComidas(uint) ([]Comida, error) { return nil, nil }
func (r *repositorioFalso) BuscarComida(uint) (Comida, error) {
	if r.comida != nil {
		return *r.comida, nil
	}
	return Comida{}, ErrNoExiste
}
func (r *repositorioFalso) CrearComida(*Comida) error                    { return nil }
func (r *repositorioFalso) GuardarComida(*Comida) error                  { return nil }
func (r *repositorioFalso) BorrarComida(uint) (int64, error)             { return 1, nil }
func (r *repositorioFalso) ListarDetalles(uint) ([]DetalleComida, error) { return nil, nil }
func (r *repositorioFalso) AlimentoEnComida(_, _, excepto uint) bool {
	r.exceptoPedido = excepto
	return r.repetido
}
func (r *repositorioFalso) BuscarDetalle(uint) (DetalleComida, error) {
	if r.detalle != nil {
		return *r.detalle, nil
	}
	return DetalleComida{}, ErrNoExiste
}
func (r *repositorioFalso) CrearDetalle(*DetalleComida) error       { return nil }
func (r *repositorioFalso) GuardarDetalle(*DetalleComida) error     { return nil }
func (r *repositorioFalso) BorrarDetalle(uint) (int64, error)       { return 1, nil }
func (r *repositorioFalso) ListarConsumos(*uint) ([]Consumo, error) { return nil, nil }
func (r *repositorioFalso) CrearConsumo(v *Consumo) error {
	v.ID = 9
	r.consumoCreado = *v
	return nil
}
func (r *repositorioFalso) ListarActividades(*uint) ([]ActividadFisica, error) { return nil, nil }
func (r *repositorioFalso) CrearActividad(*ActividadFisica) error              { return nil }
func (r *repositorioFalso) ListarPesos(*uint) ([]RegistroPeso, error)          { return nil, nil }
func (r *repositorioFalso) CrearPeso(*RegistroPeso) error                      { return nil }

func TestClienteSoloListaSusPlanes(t *testing.T) {
	repo := &repositorioFalso{usuario: Usuario{ID: 7}}
	s := NuevoServicio(repo)
	_, err := s.Planes(sesion.Sesion{Nombre: "cliente_demo", Rol: sesion.RolCliente})
	if err != nil {
		t.Fatal(err)
	}
	if repo.filtroPlanes == nil || *repo.filtroPlanes != 7 {
		t.Fatalf("filtro=%v; se esperaba usuario 7", repo.filtroPlanes)
	}
}

func TestNutricionistaListaTodosLosPlanes(t *testing.T) {
	repo := &repositorioFalso{usuario: Usuario{ID: 3}}
	s := NuevoServicio(repo)
	_, err := s.Planes(sesion.Sesion{Nombre: "nutricionista_demo", Rol: sesion.RolNutricionista})
	if err != nil {
		t.Fatal(err)
	}
	if repo.filtroPlanes != nil {
		t.Fatalf("se aplicó filtro al nutricionista: %v", *repo.filtroPlanes)
	}
}

func TestCrearConsumoTomaPropietarioDeLaSesion(t *testing.T) {
	repo := &repositorioFalso{usuario: Usuario{ID: 7}, alimentoExiste: true}
	s := NuevoServicio(repo)
	registrado := time.Now().Add(-time.Minute)
	v, err := s.CrearConsumo(sesion.Sesion{Nombre: "cliente_demo", Rol: sesion.RolCliente}, 2, 80, registrado)
	if err != nil {
		t.Fatal(err)
	}
	if v.ID != 9 || repo.consumoCreado.UsuarioID != 7 {
		t.Fatalf("consumo=%+v", repo.consumoCreado)
	}
}

func TestNutricionistaNoPuedeCrearSeguimientoComoCliente(t *testing.T) {
	s := NuevoServicio(&repositorioFalso{alimentoExiste: true})
	_, err := s.CrearConsumo(sesion.Sesion{Rol: sesion.RolNutricionista}, 1, 50, time.Now().Add(-time.Minute))
	if !errors.Is(err, ErrProhibido) {
		t.Fatalf("error=%v; se esperaba ErrProhibido", err)
	}
}

func TestRechazaPesoFueraDeRango(t *testing.T) {
	s := NuevoServicio(&repositorioFalso{})
	_, err := s.CrearPeso(sesion.Sesion{Rol: sesion.RolCliente}, 10, time.Now().Add(-time.Minute))
	if !errors.Is(err, ErrDatosInvalidos) {
		t.Fatalf("error=%v; se esperaba ErrDatosInvalidos", err)
	}
}

func TestClienteNoVeComidasDeUnPlanAjeno(t *testing.T) {
	repo := &repositorioFalso{usuario: Usuario{ID: 7}, plan: &PlanAlimenticio{ID: 4, ClienteID: 8}}
	s := NuevoServicio(repo)
	_, err := s.Comidas(sesion.Sesion{Nombre: "cliente_demo", Rol: sesion.RolCliente}, 4)
	if !errors.Is(err, ErrProhibido) {
		t.Fatalf("error=%v; se esperaba ErrProhibido", err)
	}
}

func TestNutricionistaListaSinNecesitarPerfil(t *testing.T) {
	repo := &repositorioFalso{sinPerfil: true}
	s := NuevoServicio(repo)
	if _, err := s.Consumos(sesion.Sesion{Nombre: "nutricionista_demo", Rol: sesion.RolNutricionista}, nil); err != nil {
		t.Fatalf("error=%v; el nutricionista no necesita perfil para listar", err)
	}
	if repo.pidioPerfil {
		t.Fatal("se buscó el perfil del nutricionista sin necesitarlo")
	}
}

func TestClienteSinPerfilVeListaVacia(t *testing.T) {
	s := NuevoServicio(&repositorioFalso{sinPerfil: true})
	v, err := s.Pesos(sesion.Sesion{Nombre: "cliente_nuevo", Rol: sesion.RolCliente}, nil)
	if err != nil || v == nil || len(v) != 0 {
		t.Fatalf("pesos=%v error=%v; se esperaba una lista vacía sin error", v, err)
	}
}

func TestNoRepiteUnAlimentoEnLaMismaComida(t *testing.T) {
	repo := &repositorioFalso{
		alimentoExiste: true,
		repetido:       true,
		plan:           &PlanAlimenticio{ID: 4, ClienteID: 8},
		comida:         &Comida{ID: 5, PlanID: 4},
	}
	s := NuevoServicio(repo)
	_, err := s.CrearDetalle(sesion.Sesion{Nombre: "nutricionista_demo", Rol: sesion.RolNutricionista}, 5, DetalleComida{AlimentoID: 2, CantidadG: 100})
	if !errors.Is(err, ErrAlimentoRepetido) || !errors.Is(err, ErrDatosInvalidos) {
		t.Fatalf("error=%v; se esperaba ErrAlimentoRepetido (que también es ErrDatosInvalidos)", err)
	}
}

func TestEditarUnDetalleNoChocaConsigoMismo(t *testing.T) {
	repo := &repositorioFalso{
		alimentoExiste: true,
		plan:           &PlanAlimenticio{ID: 4, ClienteID: 8},
		comida:         &Comida{ID: 5, PlanID: 4},
		detalle:        &DetalleComida{ID: 11, ComidaID: 5, AlimentoID: 2, CantidadG: 100},
	}
	s := NuevoServicio(repo)
	v, err := s.ActualizarDetalle(sesion.Sesion{Nombre: "nutricionista_demo", Rol: sesion.RolNutricionista}, 11, DetalleComida{AlimentoID: 2, CantidadG: 150})
	if err != nil {
		t.Fatal(err)
	}
	if repo.exceptoPedido != 11 || v.CantidadG != 150 {
		t.Fatalf("excepto=%d cantidad=%v; se esperaba excluir el detalle 11 y guardar 150 g", repo.exceptoPedido, v.CantidadG)
	}
}
