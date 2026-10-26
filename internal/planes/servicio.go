package planes

import "fmt"

// ServicioPlan contiene las reglas de la entidad Plan y no conoce HTTP.
type ServicioPlan struct {
	Repositorio *RepositorioPlan
}

func (s *ServicioPlan) Crear(plan *Plan) error {
	return s.Repositorio.Crear(plan)
}

func (s *ServicioPlan) ClienteExiste(clienteID uint) bool {
	return s.Repositorio.ClienteExiste(clienteID)
}

func (s *ServicioPlan) Listar(estado string) ([]Plan, error) {
	return s.Repositorio.Listar(estado)
}

func (s *ServicioPlan) ListarClientes() ([]Cliente, error) {
	return s.Repositorio.ListarClientes()
}

func (s *ServicioPlan) Buscar(id uint) (Plan, error) {
	return s.Repositorio.BuscarConCliente(id)
}

func (s *ServicioPlan) Borrar(id uint) (int64, error) {
	return s.Repositorio.Borrar(id)
}

func (s *ServicioPlan) CambiarEstado(id uint, nuevoEstado string) (Plan, error) {
	if _, existe := siguientes[nuevoEstado]; !existe {
		return Plan{}, fmt.Errorf("estado_no_permitido")
	}

	plan, err := s.Repositorio.Buscar(id)
	if err != nil {
		return Plan{}, err
	}

	if !puedePasar(plan.Estado, nuevoEstado) {
		return Plan{}, fmt.Errorf("transicion_no_permitida: de %s a %s", plan.Estado, nuevoEstado)
	}

	plan.Estado = nuevoEstado
	if err := s.Repositorio.Guardar(&plan); err != nil {
		return Plan{}, err
	}
	return plan, nil
}
