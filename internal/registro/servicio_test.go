package registro

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/sesion"
)

type repoFalso struct {
	cuenta sesion.Usuario
	perfil Perfil
	evento *Evento
	existe error
}

func (r *repoFalso) Registrar(_ context.Context, c *sesion.Usuario, p Perfil, e *Evento) error {
	if r.existe != nil {
		return r.existe
	}
	c.ID = 9
	r.cuenta, r.perfil, r.evento = *c, p, e
	return nil
}

type emisorFalso struct{}

func (emisorFalso) Emitir(u sesion.Usuario) (string, error) { return "token-de-" + u.Nombre, nil }

var ahora = time.Date(2026, 12, 6, 15, 0, 0, 0, time.UTC)

func nuevo(repo *repoFalso) *Servicio {
	s := NuevoServicio(repo, emisorFalso{})
	s.ahora = func() time.Time { return ahora }
	return s
}

func datosValidos() Datos {
	return Datos{Usuario: "Maria.Lopez", Clave: "una-clave-larga", Nombre: "María López", Correo: "Maria@Correo.ec"}
}

func TestRegistroCreaUnClienteYGuardaElOrigen(t *testing.T) {
	repo := &repoFalso{}
	d := datosValidos()
	d.Origen, d.AceptaContacto = " TikTok ", true
	llego := ahora.Add(-10 * time.Minute)
	d.LlegoEn = &llego

	token, err := nuevo(repo).Registrar(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	if token != "token-de-maria.lopez" || repo.cuenta.Rol != sesion.RolCliente || repo.cuenta.ClaveHash == d.Clave {
		t.Fatalf("token=%q cuenta=%+v; se esperaba un cliente con la clave cifrada", token, repo.cuenta)
	}
	if repo.perfil.Origen != "tiktok" || !repo.perfil.AceptaContacto || repo.perfil.Correo != "maria@correo.ec" {
		t.Fatalf("perfil=%+v", repo.perfil)
	}
	if repo.evento == nil || repo.evento.Origen != "tiktok" || !repo.evento.LlegoEn.Equal(llego) || !repo.evento.RegistradoEn.Equal(ahora) {
		t.Fatalf("evento=%+v; se esperaba la llegada y el registro con el origen", repo.evento)
	}
}

func TestSinOrigenNoHayEventoDelEmbudo(t *testing.T) {
	repo := &repoFalso{}
	if _, err := nuevo(repo).Registrar(context.Background(), datosValidos()); err != nil {
		t.Fatal(err)
	}
	if repo.evento != nil {
		t.Fatalf("evento=%+v; sin ?ref no hay fila en el embudo", repo.evento)
	}
}

func TestLlegadaImposibleSeReemplazaPorAhora(t *testing.T) {
	futuro := ahora.Add(time.Hour)
	vieja := ahora.Add(-60 * 24 * time.Hour)
	for _, llego := range []time.Time{futuro, vieja} {
		repo := &repoFalso{}
		d := datosValidos()
		d.Origen, d.LlegoEn = "instagram", &llego
		if _, err := nuevo(repo).Registrar(context.Background(), d); err != nil {
			t.Fatal(err)
		}
		if !repo.evento.LlegoEn.Equal(ahora) {
			t.Fatalf("llegada %v quedó como %v; se esperaba la hora del registro", llego, repo.evento.LlegoEn)
		}
	}
}

func TestOrigenRaroSeDescarta(t *testing.T) {
	if NormalizarOrigen("<script>") != "" || NormalizarOrigen("Facebook") != "facebook" {
		t.Fatal("el origen debe quedar en minúsculas y descartar caracteres raros")
	}
}

func TestRegistroValidaLosDatos(t *testing.T) {
	casos := map[string]func(*Datos){
		"usuario corto":   func(d *Datos) { d.Usuario = "ab" },
		"clave corta":     func(d *Datos) { d.Clave = "corta" },
		"sin nombre":      func(d *Datos) { d.Nombre = " " },
		"correo inválido": func(d *Datos) { d.Correo = "maria@" },
	}
	for nombre, cambiar := range casos {
		d := datosValidos()
		cambiar(&d)
		_, err := nuevo(&repoFalso{}).Registrar(context.Background(), d)
		var invalido ErrValidacion
		if !errors.As(err, &invalido) {
			t.Errorf("%s: error=%v; se esperaba ErrValidacion", nombre, err)
		}
	}
}

func TestUsuarioRepetidoSeInforma(t *testing.T) {
	_, err := nuevo(&repoFalso{existe: ErrUsuarioExiste}).Registrar(context.Background(), datosValidos())
	if !errors.Is(err, ErrUsuarioExiste) {
		t.Fatalf("error=%v", err)
	}
}
