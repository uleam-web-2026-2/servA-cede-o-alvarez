package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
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
	// TiempoIA es lo que se espera al modelo: un segundo menos que
	// TiempoEspera, para que la API alcance a responder el 503 con su mensaje.
	TiempoIA time.Duration
	// LimiteIA es cuántas veces por hora puede usar el asistente cada usuario (1 a 20).
	LimiteIA    int
	OrigenFront string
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
	c.TiempoIA = c.TiempoEspera - time.Second
	if c.TiempoIA < time.Second {
		c.TiempoIA = time.Second
	}

	limite := os.Getenv("LIMITE_IA_POR_HORA")
	if limite == "" {
		limite = "10"
	}
	c.LimiteIA, err = strconv.Atoi(limite)
	if err != nil || c.LimiteIA < 1 || c.LimiteIA > 20 {
		return c, fmt.Errorf("LIMITE_IA_POR_HORA debe ser un entero de 1 a 20, llego %q", limite)
	}
	c.OrigenFront = strings.TrimRight(strings.TrimSpace(os.Getenv("ORIGEN_FRONT")), "/")
	if c.OrigenFront == "" {
		c.OrigenFront = "http://localhost:5173"
	}
	return c, nil
}
