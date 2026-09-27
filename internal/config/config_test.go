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
