package almacen

import (
	"context"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/registro"
	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
	"gorm.io/gorm"
)

// RegistroGorm crea la cuenta, el perfil y el evento del embudo juntos.
type RegistroGorm struct{ DB *gorm.DB }

var _ registro.Repositorio = (*RegistroGorm)(nil)

func (r *RegistroGorm) Registrar(ctx context.Context, cuenta *sesion.Usuario, perfil registro.Perfil, evento *registro.Evento) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var repetidos int64
		if err := tx.Model(&sesion.Usuario{}).Where("nombre = ?", cuenta.Nombre).Count(&repetidos).Error; err != nil {
			return err
		}
		if repetidos > 0 {
			return registro.ErrUsuarioExiste
		}
		if err := tx.Table("usuarios").Where("correo = ?", perfil.Correo).Count(&repetidos).Error; err != nil {
			return err
		}
		if repetidos > 0 {
			return registro.ErrCorreoExiste
		}
		if err := tx.Create(cuenta).Error; err != nil {
			if esErrorPG(err, codigoValorRepetido) {
				return registro.ErrUsuarioExiste
			}
			return err
		}
		var usuarioID int64
		err := tx.Raw(`INSERT INTO usuarios (cuenta_nombre, nombre, correo, rol, origen, acepta_contacto)
			VALUES (?, ?, ?, ?, ?, ?) RETURNING id`,
			perfil.Cuenta, perfil.Nombre, perfil.Correo, sesion.RolCliente, perfil.Origen, perfil.AceptaContacto).Scan(&usuarioID).Error
		if err != nil {
			if esErrorPG(err, codigoValorRepetido) {
				return registro.ErrCorreoExiste
			}
			return err
		}
		if evento == nil {
			return nil
		}
		return tx.Exec(`INSERT INTO eventos_embudo (usuario_id, origen, llego_en, registrado_en) VALUES (?, ?, ?, ?)`,
			usuarioID, evento.Origen, evento.LlegoEn, evento.RegistradoEn).Error
	})
}

// EmbudoGorm anota en el embudo cuándo una persona completó la operación con el cupón.
type EmbudoGorm struct{ DB *gorm.DB }

// CompletarConCupon marca la primera vez; si el mensaje se repite no cambia nada.
func (r *EmbudoGorm) CompletarConCupon(ctx context.Context, cuenta, cupon string) error {
	return r.DB.WithContext(ctx).Exec(`
		UPDATE eventos_embudo e SET completado_en = CURRENT_TIMESTAMP, cupon = ?
		FROM usuarios u
		WHERE e.usuario_id = u.id AND u.cuenta_nombre = ? AND e.completado_en IS NULL`, cupon, cuenta).Error
}
