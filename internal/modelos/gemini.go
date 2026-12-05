package modelos

import (
	"context"
	"errors"
	"strings"
)

// Gemini llama a la API REST de Google (generateContent).
type Gemini struct {
	URL    string // https://generativelanguage.googleapis.com
	Clave  string
	Modelo string // por ejemplo, gemini-3.5-flash-lite
}

type parteGemini struct {
	Text string `json:"text"`
}

func (g Gemini) Completar(ctx context.Context, instrucciones, texto string) (string, error) {
	if g.Clave == "" {
		return "", errors.New("gemini: falta GEMINI_API_KEY")
	}
	cuerpo := map[string]any{
		"systemInstruction": map[string]any{"parts": []parteGemini{{Text: instrucciones}}},
		"contents":          []map[string]any{{"role": "user", "parts": []parteGemini{{Text: texto}}}},
		// Le pide responder solo JSON.
		"generationConfig": map[string]any{"responseMimeType": "application/json", "temperature": 0},
	}
	var respuesta struct {
		Candidates []struct {
			Content struct {
				Parts []parteGemini `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	url := strings.TrimSuffix(g.URL, "/") + "/v1beta/models/" + g.Modelo + ":generateContent"
	if err := enviar(ctx, "gemini", url, map[string]string{"x-goog-api-key": g.Clave}, cuerpo, &respuesta); err != nil {
		return "", err
	}
	if len(respuesta.Candidates) == 0 {
		return "", errors.New("gemini: respondió sin candidatos")
	}
	var b strings.Builder
	for _, parte := range respuesta.Candidates[0].Content.Parts {
		b.WriteString(parte.Text)
	}
	return b.String(), nil
}
