package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL            string
	Puerto                 string
	ClaveFirma             string
	ClaveClienteDemo       string
	ClaveClienteDosDemo    string
	ClaveNutricionistaDemo string
	AutoMigrate            bool
	TiempoEspera           time.Duration
}

func Cargar() (Config, error) {
	_ = godotenv.Load()

	var c Config
	c.DatabaseURL = os.Getenv("DATABASE_URL")
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("falta DATABASE_URL (copie .env.example a .env y complete la contrasena)")
	}

	c.Puerto = os.Getenv("PUERTO")
	if c.Puerto == "" {
		c.Puerto = "8080"
	}

	c.ClaveFirma = os.Getenv("CLAVE_FIRMA")
	if c.ClaveFirma == "" {
		return c, fmt.Errorf("falta CLAVE_FIRMA (use una clave larga y aleatoria en .env)")
	}
	c.ClaveClienteDemo = os.Getenv("CLIENTE_DEMO_CLAVE")
	if c.ClaveClienteDemo == "" {
		return c, fmt.Errorf("falta CLIENTE_DEMO_CLAVE para sembrar la cuenta de demostración")
	}
	c.ClaveClienteDosDemo = os.Getenv("CLIENTE_DOS_DEMO_CLAVE")
	if c.ClaveClienteDosDemo == "" {
		return c, fmt.Errorf("falta CLIENTE_DOS_DEMO_CLAVE para sembrar la segunda cuenta de cliente")
	}
	c.ClaveNutricionistaDemo = os.Getenv("NUTRICIONISTA_DEMO_CLAVE")
	if c.ClaveNutricionistaDemo == "" {
		return c, fmt.Errorf("falta NUTRICIONISTA_DEMO_CLAVE para sembrar la cuenta de demostración")
	}
	auto := os.Getenv("AUTO_MIGRATE")
	if auto == "" {
		auto = "false"
	}
	var parseErr error
	c.AutoMigrate, parseErr = strconv.ParseBool(auto)
	if parseErr != nil {
		return c, fmt.Errorf("AUTO_MIGRATE debe ser true o false, llego %q", auto)
	}

	segundos := os.Getenv("TIEMPO_ESPERA_SEGUNDOS")
	if segundos == "" {
		segundos = "5"
	}

	n, err := strconv.Atoi(segundos)
	if err != nil || n <= 0 {
		return c, fmt.Errorf("TIEMPO_ESPERA_SEGUNDOS debe ser un entero mayor que cero, llego %q", segundos)
	}

	c.TiempoEspera = time.Duration(n) * time.Second
	return c, nil
}
