package config

import (
	"strings"
	"testing"
)

func TestCargarSinDatabaseURLFalla(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	_, err := Cargar()
	if err == nil {
		t.Fatal("se esperaba un error por DATABASE_URL vacia y no hubo")
	}

	if !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("el error no dice que falta DATABASE_URL: %v", err)
	}
}

func TestCargarNormalizaOrigenFront(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://ejemplo")
	t.Setenv("CLAVE_FIRMA", "clave")
	t.Setenv("CLIENTE_DEMO_CLAVE", "cliente")
	t.Setenv("CLIENTE_DOS_DEMO_CLAVE", "cliente-dos")
	t.Setenv("NUTRICIONISTA_DEMO_CLAVE", "nutricionista")
	t.Setenv("ORIGEN_FRONT", "  https://nutribalance.example///  ")

	c, err := Cargar()
	if err != nil {
		t.Fatalf("Cargar() devolvió error: %v", err)
	}
	if c.OrigenFront != "https://nutribalance.example" {
		t.Fatalf("origen normalizado=%q; se esperaba sin espacios ni barras finales", c.OrigenFront)
	}
}
