package planes

import "errors"

// repoFalso guarda los planes en memoria para probar el servicio sin PostgreSQL.
type repoFalso struct {
	planes     map[uint]Plan
	siguiente  uint
	errGuardar error
}

func nuevoRepoFalso(iniciales ...Plan) *repoFalso {
	r := &repoFalso{planes: map[uint]Plan{}, siguiente: 1}
	for _, p := range iniciales {
		r.planes[p.ID] = p
		if p.ID >= r.siguiente {
			r.siguiente = p.ID + 1
		}
	}
	return r
}

func (r *repoFalso) Crear(plan *Plan) error {
	plan.ID = r.siguiente
	r.siguiente++
	r.planes[plan.ID] = *plan
	return nil
}

func (r *repoFalso) PerfilIDPorCuenta(cuenta string) (uint, error) {
	if cuenta == "nutricionista_demo" {
		return 3, nil
	}
	return 1, nil
}

// Perfiles de ejemplo: 1 y 2 son clientes; 3 es el nutricionista.
func (r *repoFalso) PerfilPorID(id uint) (Perfil, error) {
	perfiles := map[uint]Perfil{
		1: {ID: 1, Cuenta: "cliente_demo", Rol: "cliente"},
		2: {ID: 2, Cuenta: "cliente_dos_demo", Rol: "cliente"},
		3: {ID: 3, Cuenta: "nutricionista_demo", Rol: "nutricionista"},
	}
	perfil, ok := perfiles[id]
	if !ok {
		return Perfil{}, ErrSinPerfil
	}
	return perfil, nil
}

func (r *repoFalso) ClienteExiste(clienteID uint) bool { return clienteID == 1 }

func (r *repoFalso) Listar(estado string) ([]Plan, error) {
	var lista []Plan
	for _, p := range r.planes {
		if estado == "" || p.Estado == estado {
			lista = append(lista, p)
		}
	}
	return lista, nil
}

func (r *repoFalso) ListarClientes() ([]Cliente, error) { return nil, nil }

func (r *repoFalso) Buscar(id uint) (Plan, error) {
	p, ok := r.planes[id]
	if !ok {
		return Plan{}, ErrNoExiste
	}
	return p, nil
}

func (r *repoFalso) Guardar(plan *Plan) error {
	if r.errGuardar != nil {
		return r.errGuardar
	}
	if _, ok := r.planes[plan.ID]; !ok {
		return ErrNoExiste
	}
	r.planes[plan.ID] = *plan
	return nil
}

func (r *repoFalso) Borrar(id uint) (int64, error) {
	if _, ok := r.planes[id]; !ok {
		return 0, nil
	}
	delete(r.planes, id)
	return 1, nil
}

var errBaseCaida = errors.New("la base no respondió")
