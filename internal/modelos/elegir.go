package modelos

import (
	"fmt"
	"strings"

	"github.com/uleam-web-2026-2/servA-cede-o-alvarez/internal/asistente"
)

// Valores por defecto. Los modelos cambian: si el proveedor dice que uno no
// existe o ya no es gratuito, se elige otro con GEMINI_MODELO o GROQ_MODELO,
// sin tocar el código.
const (
	urlGemini    = "https://generativelanguage.googleapis.com"
	urlGroq      = "https://api.groq.com"
	modeloGemini = "gemini-3.5-flash-lite"
	modeloGroq   = "llama-3.3-70b-versatile"
)

// Elegir arma el adaptador que nombra PROVEEDOR_IA (gemini por defecto).
// Para cambiar de proveedor se cambia la variable; para agregar uno nuevo, un
// archivo en este paquete y un case aquí. internal/asistente no se toca.
func Elegir(variable func(string) string) (asistente.Modelo, error) {
	valor := func(nombre, porDefecto string) string {
		if v := strings.TrimSpace(variable(nombre)); v != "" {
			return v
		}
		return porDefecto
	}
	switch proveedor := strings.ToLower(valor("PROVEEDOR_IA", "gemini")); proveedor {
	case "gemini":
		return Gemini{URL: valor("GEMINI_URL", urlGemini), Clave: variable("GEMINI_API_KEY"), Modelo: valor("GEMINI_MODELO", modeloGemini)}, nil
	case "groq":
		return Groq{URL: valor("GROQ_URL", urlGroq), Clave: variable("GROQ_API_KEY"), Modelo: valor("GROQ_MODELO", modeloGroq)}, nil
	default:
		return nil, fmt.Errorf("PROVEEDOR_IA debe ser gemini o groq, llegó %q", proveedor)
	}
}
