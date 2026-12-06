package planes

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

// ServicioPlan contiene las reglas de la entidad Plan y no conoce HTTP.
type ServicioPlan struct {
	repo     Repositorio
	avisos   Avisador
	anulador AnuladorDePagos
}

// AnuladorDePagos anula los pagos por confirmar de un plan que se cancela.
// El servicio no sabe cómo se guardan los pagos: solo pide anularlos.
type AnuladorDePagos interface {
	AnularPendientes(ctx context.Context, planID uint) (int64, error)
}

// AnularPagosCon conecta quién anula los pagos al cancelar un plan.
func (s *ServicioPlan) AnularPagosCon(a AnuladorDePagos) {
	s.anulador = a
}

func NuevoServicio(repo Repositorio) *ServicioPlan {
	return &ServicioPlan{repo: repo}
}

// AvisarCon conecta el servicio con quien entrega los avisos. Sin llamarla,
// el servicio funciona igual que antes y no avisa a nadie.
func (s *ServicioPlan) AvisarCon(a Avisador) {
	s.avisos = a
}

// Crear registra el plan que un cliente solicita para sí mismo: el dueño ya
// viene en plan.Dueno (sale del token) y es también quien lo creó.
func (s *ServicioPlan) Crear(plan *Plan) error {
	return s.crear(plan, plan.Dueno)
}

// CrearParaCliente registra un plan que un nutricionista arma para un cliente.
// El dueño es la cuenta de ese cliente, no la de quien lo registra: así el aviso
// de cambio de estado le llega al cliente y el plan aparece en su lista.
func (s *ServicioPlan) CrearParaCliente(plan *Plan, perfilClienteID uint, creador string) error {
	perfil, err := s.repo.PerfilPorID(perfilClienteID)
	if err != nil {
		return err
	}
	if perfil.Rol != sesion.RolCliente {
		return ErrPerfilNoCliente
	}
	plan.Dueno = perfil.Cuenta
	plan.UsuarioClienteID = &perfil.ID
	return s.crear(plan, creador)
}

func (s *ServicioPlan) crear(plan *Plan, creador string) error {
	plan.Estado = "solicitado"
	if plan.UsuarioClienteID == nil && plan.Dueno != "" {
		perfilID, err := s.repo.PerfilIDPorCuenta(plan.Dueno)
		if err != nil {
			return err
		}
		plan.UsuarioClienteID = &perfilID
	}
	if err := s.repo.Crear(plan); err != nil {
		return err
	}
	// Después de guardar: quienes administran se enteran del plan nuevo sin
	// recargar. Quien lo creó no recibe su propio aviso.
	if s.avisos != nil {
		s.avisos.AvisarAdministracion(Aviso{Tipo: "plan_nuevo", ID: plan.ID, Estado: plan.Estado}, creador)
	}
	return nil
}

func (s *ServicioPlan) ClienteExiste(clienteID uint) bool {
	return s.repo.ClienteExiste(clienteID)
}

func (s *ServicioPlan) Listar(estado string) ([]Plan, error) {
	return s.repo.Listar(estado)
}

// Visor describe quién consulta los planes: el nutricionista ve todos; un
// cliente, solo los que creó con su cuenta.
type Visor struct {
	Cuenta string
	VeTodo bool
}

func (v Visor) puedeVer(plan Plan) bool {
	return v.VeTodo || (v.Cuenta != "" && plan.Dueno == v.Cuenta)
}

// ListarPara devuelve solo los planes que el visor puede ver.
func (s *ServicioPlan) ListarPara(v Visor, estado string) ([]Plan, error) {
	lista, err := s.repo.Listar(estado)
	if err != nil || v.VeTodo {
		return lista, err
	}
	propios := make([]Plan, 0, len(lista))
	for _, plan := range lista {
		if v.puedeVer(plan) {
			propios = append(propios, plan)
		}
	}
	return propios, nil
}

// BuscarPara responde ErrNoExiste si el plan es de otra persona: así un cliente
// no puede ni confirmar que existe un plan ajeno.
func (s *ServicioPlan) BuscarPara(v Visor, id uint) (Plan, error) {
	plan, err := s.repo.Buscar(id)
	if err != nil {
		return Plan{}, err
	}
	if !v.puedeVer(plan) {
		return Plan{}, ErrNoExiste
	}
	return plan, nil
}

func (s *ServicioPlan) ListarClientes() ([]Cliente, error) {
	return s.repo.ListarClientes()
}

func (s *ServicioPlan) Buscar(id uint) (Plan, error) {
	return s.repo.Buscar(id)
}

func (s *ServicioPlan) Borrar(id uint) (int64, error) {
	return s.repo.Borrar(id)
}

func (s *ServicioPlan) Actualizar(id uint, cambios Plan) (Plan, error) {
	plan, err := s.repo.Buscar(id)
	if err != nil {
		return Plan{}, err
	}
	plan.Nombre = cambios.Nombre
	plan.CaloriasDiarias = cambios.CaloriasDiarias
	if err := s.repo.Guardar(&plan); err != nil {
		return Plan{}, err
	}
	return plan, nil
}

func (s *ServicioPlan) CambiarEstado(id uint, nuevoEstado string) (Plan, error) {
	return s.CambiarEstadoComo(id, nuevoEstado, "")
}

// CambiarEstadoComo asigna el plan al perfil del nutricionista que realiza la
// transición. La variante sin cuenta se conserva para pruebas y uso interno.
func (s *ServicioPlan) CambiarEstadoComo(id uint, nuevoEstado, cuentaNutricionista string) (Plan, error) {
	if nuevoEstado == "pagada" {
		return Plan{}, fmt.Errorf("transicion_no_permitida: pagada solo puede asignarse por un pago aprobado")
	}
	if _, existe := siguientes[nuevoEstado]; !existe {
		return Plan{}, fmt.Errorf("estado_no_permitido")
	}

	plan, err := s.repo.Buscar(id)
	if err != nil {
		return Plan{}, err
	}

	if !puedePasar(plan.Estado, nuevoEstado) {
		return Plan{}, fmt.Errorf("transicion_no_permitida: de %s a %s", plan.Estado, nuevoEstado)
	}

	plan.Estado = nuevoEstado
	if cuentaNutricionista != "" {
		perfilID, err := s.repo.PerfilIDPorCuenta(cuentaNutricionista)
		if err != nil {
			return Plan{}, err
		}
		plan.NutricionistaID = &perfilID
	}
	if err := s.repo.Guardar(&plan); err != nil {
		return Plan{}, err
	}
	// Cancelar con un pago por confirmar: ese pago ya no vale. Si la anulación
	// fallara, confirmar el pago de un plan cancelado igual responde 409.
	if nuevoEstado == "cancelado" && s.anulador != nil {
		if _, err := s.anulador.AnularPendientes(context.Background(), plan.ID); err != nil {
			slog.Warn("no se pudieron anular los pagos del plan cancelado", "plan_id", plan.ID, "error", err)
		}
	}
	// Después de guardar: no se avisa de un estado que no quedó en la base.
	// Se le avisa solo al dueño del plan, y a nadie más.
	if s.avisos != nil && plan.Dueno != "" {
		s.avisos.Enviar(plan.Dueno, Aviso{Tipo: "estado_cambiado", ID: plan.ID, Estado: plan.Estado})
	}
	return plan, nil
}

// AplicarPagoAprobado es la única operación que puede llevar un plan a pagada.
// La llamada la realiza el consumidor de cobro_resuelto, no HTTP.
func (s *ServicioPlan) AplicarPagoAprobado(id uint) (Plan, error) {
	plan, err := s.repo.Buscar(id)
	if err != nil {
		return Plan{}, err
	}
	if plan.Estado == "pagada" {
		return plan, nil
	}
	if !puedePasar(plan.Estado, "pagada") {
		return Plan{}, fmt.Errorf("%w (está en %s)", ErrNoPuedeQuedarPagado, plan.Estado)
	}
	plan.Estado = "pagada"
	if err := s.repo.Guardar(&plan); err != nil {
		return Plan{}, err
	}
	if s.avisos != nil && plan.Dueno != "" {
		s.avisos.Enviar(plan.Dueno, Aviso{Tipo: "pago_aprobado", ID: plan.ID, Estado: plan.Estado})
	}
	return plan, nil
}
