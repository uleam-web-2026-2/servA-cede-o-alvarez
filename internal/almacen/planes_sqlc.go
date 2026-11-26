package almacen

import (
	"context"
	"database/sql"
	"errors"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/almacen/filas"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/planes"
)

// PlanesSqlc reemplaza Buscar y Guardar con sqlc; las demás operaciones
// continúan delegadas al adaptador GORM integrado.
type PlanesSqlc struct {
	*PlanesGorm
	q *filas.Queries
}

var _ planes.Repositorio = (*PlanesSqlc)(nil)

func NuevoPlanesSqlc(gorm *PlanesGorm, conexion *sql.DB) *PlanesSqlc {
	return &PlanesSqlc{PlanesGorm: gorm, q: filas.New(conexion)}
}

func (a *PlanesSqlc) Buscar(id uint) (planes.Plan, error) {
	fila, err := a.q.BuscarPlan(context.Background(), int64(id))
	if errors.Is(err, sql.ErrNoRows) {
		return planes.Plan{}, planes.ErrNoExiste
	}
	if err != nil {
		return planes.Plan{}, err
	}
	return planes.Plan{
		ID: uint(fila.ID), ClienteID: uint(fila.ClienteID),
		Nombre: fila.Nombre, CaloriasDiarias: int(fila.CaloriasDiarias),
		Estado: fila.Estado, Dueno: fila.Dueno,
		Cliente: &planes.Cliente{
			ID: uint(fila.ClienteIDRef), Nombre: fila.ClienteNombre,
			Correo: fila.ClienteCorreo, ObjetivoCalorico: int(fila.ClienteObjetivoCalorico),
		},
	}, nil
}

func (a *PlanesSqlc) Guardar(plan *planes.Plan) error {
	filasAfectadas, err := a.q.GuardarPlan(context.Background(), filas.GuardarPlanParams{
		ID: int64(plan.ID), ClienteID: int64(plan.ClienteID),
		Nombre: plan.Nombre, CaloriasDiarias: int64(plan.CaloriasDiarias),
		Estado: plan.Estado,
	})
	if err == nil && filasAfectadas == 0 {
		return planes.ErrNoExiste
	}
	return err
}
