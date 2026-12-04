// Package registro crea cuentas de cliente y anota de dónde llegó cada persona
// (el embudo de la red social del Hito 3).
package registro

import (
	"context"
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUsuarioExiste = errors.New("ese nombre de usuario ya está en uso")
	ErrCorreoExiste  = errors.New("ese correo ya tiene una cuenta")
)

// ErrValidacion explica qué dato no cumple las reglas.
type ErrValidacion struct{ Mensaje string }

func (e ErrValidacion) Error() string { return e.Mensaje }

// Datos es lo que la persona escribe al registrarse. Origen y LlegoEn los
// pone el cliente web si la persona entró por un enlace con ?ref=.
type Datos struct {
	Usuario        string     `json:"usuario"`
	Clave          string     `json:"clave"`
	Nombre         string     `json:"nombre"`
	Correo         string     `json:"correo"`
	AceptaContacto bool       `json:"acepta_contacto"`
	Origen         string     `json:"origen"`
	LlegoEn        *time.Time `json:"llego_en"`
}

// Perfil es la fila nueva de usuarios (el perfil de negocio de la cuenta).
type Perfil struct {
	Cuenta         string
	Nombre         string
	Correo         string
	Origen         string
	AceptaContacto bool
}

// Evento es la fila del embudo: solo existe si la persona llegó con un origen.
type Evento struct {
	Origen       string
	LlegoEn      time.Time
	RegistradoEn time.Time
}

type Repositorio interface {
	// Registrar crea la cuenta, el perfil y, si lo hay, el evento, en una
	// transacción. Devuelve ErrUsuarioExiste o ErrCorreoExiste.
	Registrar(ctx context.Context, cuenta *sesion.Usuario, perfil Perfil, evento *Evento) error
}

type Emisor interface {
	Emitir(sesion.Usuario) (string, error)
}

type Servicio struct {
	repo   Repositorio
	tokens Emisor
	ahora  func() time.Time
}

func NuevoServicio(repo Repositorio, tokens Emisor) *Servicio {
	return &Servicio{repo: repo, tokens: tokens, ahora: time.Now}
}

var (
	patronUsuario = regexp.MustCompile(`^[a-z0-9_.]{3,30}$`)
	patronOrigen  = regexp.MustCompile(`^[a-z0-9_-]{1,30}$`)
)

// LlegadaMaxima: una llegada más antigua que esto no se toma del cliente.
const LlegadaMaxima = 30 * 24 * time.Hour

// NormalizarOrigen deja el código de campaña en minúsculas; uno raro se descarta.
func NormalizarOrigen(origen string) string {
	o := strings.ToLower(strings.TrimSpace(origen))
	if !patronOrigen.MatchString(o) {
		return ""
	}
	return o
}

func validar(d *Datos) error {
	d.Usuario = strings.ToLower(strings.TrimSpace(d.Usuario))
	d.Nombre = strings.TrimSpace(d.Nombre)
	d.Correo = strings.ToLower(strings.TrimSpace(d.Correo))
	switch {
	case !patronUsuario.MatchString(d.Usuario):
		return ErrValidacion{"el usuario debe tener de 3 a 30 letras minúsculas, números, punto o guion bajo"}
	case len(d.Clave) < 8 || len(d.Clave) > 72:
		return ErrValidacion{"la contraseña debe tener entre 8 y 72 caracteres"}
	case len([]rune(d.Nombre)) < 2 || len([]rune(d.Nombre)) > 80:
		return ErrValidacion{"escribe tu nombre (de 2 a 80 caracteres)"}
	}
	if direccion, err := mail.ParseAddress(d.Correo); err != nil || direccion.Address != d.Correo || !strings.Contains(d.Correo, ".") {
		return ErrValidacion{"el correo no es válido"}
	}
	return nil
}

// Registrar crea una cuenta de cliente y devuelve su token, para entrar enseguida.
// Nadie se registra como nutricionista: ese rol lo da el equipo.
func (s *Servicio) Registrar(ctx context.Context, d Datos) (string, error) {
	if err := validar(&d); err != nil {
		return "", err
	}
	resumen, err := bcrypt.GenerateFromPassword([]byte(d.Clave), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	ahora := s.ahora().UTC()
	origen := NormalizarOrigen(d.Origen)
	var evento *Evento
	if origen != "" {
		llego := ahora
		if d.LlegoEn != nil && !d.LlegoEn.After(ahora) && ahora.Sub(*d.LlegoEn) <= LlegadaMaxima {
			llego = d.LlegoEn.UTC()
		}
		evento = &Evento{Origen: origen, LlegoEn: llego, RegistradoEn: ahora}
	}
	cuenta := sesion.Usuario{Nombre: d.Usuario, Rol: sesion.RolCliente, ClaveHash: string(resumen)}
	perfil := Perfil{Cuenta: d.Usuario, Nombre: d.Nombre, Correo: d.Correo, Origen: origen, AceptaContacto: d.AceptaContacto}
	if err := s.repo.Registrar(ctx, &cuenta, perfil, evento); err != nil {
		return "", err
	}
	return s.tokens.Emitir(cuenta)
}
