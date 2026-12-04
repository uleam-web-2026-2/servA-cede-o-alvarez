package almacen

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// Códigos de error de PostgreSQL que la aplicación traduce a errores del negocio.
const (
	codigoValorRepetido = "23505" // unique_violation
	codigoClaveForanea  = "23503" // foreign_key_violation
)

func esErrorPG(err error, codigo string) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == codigo
}
