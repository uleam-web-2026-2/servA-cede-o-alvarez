package planes

import "fmt"

// ServicioPlan contiene las reglas de la entidad Plan y no conoce HTTP.
type ServicioPlan struct {
	repo Repositorio
}

func NuevoServicio(repo Repositorio) *ServicioPlan {
	return &ServicioPlan{repo: repo}
}

func (s *ServicioPlan) Crear(plan *Plan) error {
	plan.Estado = "solicitado"
	return s.repo.Crear(plan)
}

func (s *ServicioPlan) ClienteExiste(clienteID uint) bool {
	return s.repo.ClienteExiste(clienteID)
}

func (s *ServicioPlan) Listar(estado string) ([]Plan, error) {
	return s.repo.Listar(estado)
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
	if err := s.repo.Guardar(&plan); err != nil {
		return Plan{}, err
	}
	return plan, nil
}
