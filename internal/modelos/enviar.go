// Package modelos tiene un adaptador por proveedor de IA. Cada uno cumple la
// interfaz asistente.Modelo; el negocio no sabe cuál está en uso.
package modelos

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// cliente es el mismo para los dos adaptadores. El tiempo de cada llamada lo
// pone el negocio con el contexto; este es solo un tope de seguridad.
var cliente = &http.Client{Timeout: 15 * time.Second}

// enviar hace el POST con JSON y deja la respuesta en destino. Si el proveedor
// responde un código distinto de 200, devuelve su mensaje de error: va al
// registro, nunca al usuario.
func enviar(ctx context.Context, proveedor, url string, cabeceras map[string]string, cuerpo, destino any) error {
	datos, err := json.Marshal(cuerpo)
	if err != nil {
		return fmt.Errorf("%s: armar la petición: %w", proveedor, err)
	}
	peticion, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(datos))
	if err != nil {
		return fmt.Errorf("%s: %w", proveedor, err)
	}
	peticion.Header.Set("Content-Type", "application/json")
	for nombre, valor := range cabeceras {
		peticion.Header.Set(nombre, valor)
	}
	respuesta, err := cliente.Do(peticion)
	if err != nil {
		return fmt.Errorf("%s: %w", proveedor, err)
	}
	defer respuesta.Body.Close()
	leido, err := io.ReadAll(io.LimitReader(respuesta.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("%s: leer la respuesta: %w", proveedor, err)
	}
	if respuesta.StatusCode != http.StatusOK {
		// Gemini y Groq responden {"error": {"message": "..."}} cuando algo falla.
		var fallo struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(leido, &fallo)
		if fallo.Error.Message == "" {
			fallo.Error.Message = http.StatusText(respuesta.StatusCode)
		}
		return fmt.Errorf("%s: respondió %d: %s", proveedor, respuesta.StatusCode, fallo.Error.Message)
	}
	if err := json.Unmarshal(leido, destino); err != nil {
		return fmt.Errorf("%s: la respuesta no tiene la forma esperada: %w", proveedor, err)
	}
	return nil
}
