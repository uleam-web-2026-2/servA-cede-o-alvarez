package planes

import "fmt"

// ServicioPlan contiene las reglas de la entidad Plan y no conoce HTTP.
type ServicioPlan struct {
	repo   Repositorio
	avisos Avisador
}

func NuevoServicio(repo Repositorio) *ServicioPlan {
	return &ServicioPlan{repo: repo}
}

// AvisarCon conecta el servicio con quien entrega los avisos. Sin llamarla,
// el servicio funciona igual que antes y no avisa a nadie.
func (s *ServicioPlan) AvisarCon(a Avisador) {
	s.avisos = a
}

func (s *ServicioPlan) Crear(plan *Plan) error {
	plan.Estado = "solicitado"
	if plan.Dueno != "" {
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
	// recargar. Quien lo creó (el dueño) no recibe su propio aviso.
	if s.avisos != nil {
		s.avisos.AvisarAdministracion(Aviso{Tipo: "plan_nuevo", ID: plan.ID, Estado: plan.Estado}, plan.Dueno)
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
	// Después de guardar: no se avisa de un estado que no quedó en la base.
	// Se le avisa solo al dueño del plan, y a nadie más.
	if s.avisos != nil && plan.Dueno != "" {
		s.avisos.Enviar(plan.Dueno, Aviso{Tipo: "estado_cambiado", ID: plan.ID, Estado: plan.Estado})
	}
	return plan, nil
}
