package modelos

import (
	"context"
	"errors"
	"strings"
)

// Groq usa la misma forma que la API de OpenAI (chat/completions).
type Groq struct {
	URL    string // https://api.groq.com
	Clave  string
	Modelo string // por ejemplo, llama-3.3-70b-versatile
}

type mensajeGroq struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (g Groq) Completar(ctx context.Context, instrucciones, texto string) (string, error) {
	if g.Clave == "" {
		return "", errors.New("groq: falta GROQ_API_KEY")
	}
	cuerpo := map[string]any{
		"model": g.Modelo,
		"messages": []mensajeGroq{
			{Role: "system", Content: instrucciones},
			{Role: "user", Content: texto},
		},
		// En el modo JSON, las instrucciones tienen que decir «JSON»: las del asistente lo dicen.
		"response_format": map[string]string{"type": "json_object"},
		"temperature":     0,
	}
	var respuesta struct {
		Choices []struct {
			Message mensajeGroq `json:"message"`
		} `json:"choices"`
	}
	url := strings.TrimSuffix(g.URL, "/") + "/openai/v1/chat/completions"
	if err := enviar(ctx, "groq", url, map[string]string{"Authorization": "Bearer " + g.Clave}, cuerpo, &respuesta); err != nil {
		return "", err
	}
	if len(respuesta.Choices) == 0 {
		return "", errors.New("groq: respondió sin opciones")
	}
	return respuesta.Choices[0].Message.Content, nil
}
