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
	plan := planes.Plan{
		ID:     uint(fila.ID),
		Nombre: fila.Nombre, CaloriasDiarias: int(fila.CaloriasDiarias),
		Estado: fila.Estado, Dueno: fila.Dueno, Creado: fila.Creado,
	}
	if fila.ClienteID.Valid {
		id := uint(fila.ClienteID.Int64)
		plan.ClienteID = &id
	}
	// La ficha histórica es opcional: llega por LEFT JOIN y puede no existir.
	if fila.ClienteIDRef.Valid {
		plan.Cliente = &planes.Cliente{
			ID: uint(fila.ClienteIDRef.Int64), Nombre: fila.ClienteNombre.String,
			Correo: fila.ClienteCorreo.String, ObjetivoCalorico: int(fila.ClienteObjetivoCalorico.Int64),
		}
	}
	if fila.UsuarioClienteID.Valid {
		id := uint(fila.UsuarioClienteID.Int64)
		plan.UsuarioClienteID = &id
	}
	if fila.NutricionistaID.Valid {
		id := uint(fila.NutricionistaID.Int64)
		plan.NutricionistaID = &id
	}
	return plan, nil
}

func (a *PlanesSqlc) Guardar(plan *planes.Plan) error {
	filasAfectadas, err := a.q.GuardarPlan(context.Background(), filas.GuardarPlanParams{
		ID: int64(plan.ID), ClienteID: enteroNulo(plan.ClienteID),
		Nombre: plan.Nombre, CaloriasDiarias: int64(plan.CaloriasDiarias),
		Estado: plan.Estado, UsuarioClienteID: enteroNulo(plan.UsuarioClienteID),
		NutricionistaID: enteroNulo(plan.NutricionistaID),
	})
	if err == nil && filasAfectadas == 0 {
		return planes.ErrNoExiste
	}
	return err
}

func enteroNulo(id *uint) sql.NullInt64 {
	if id == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*id), Valid: true}
}
