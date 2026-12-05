package modelos

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Proveedores falsos con httptest: comprueban la ruta, la cabecera de la clave
// y el cuerpo, y responden con la forma de la documentación de cada API. Así
// los adaptadores se prueban en la integración continua, sin claves.

const respuestaModelo = `{"entendido": true, "consumos": [{"alimento_id": 2, "cantidad_g": 120}]}`

func TestGeminiEnviaLaPeticionYLeeElTexto(t *testing.T) {
	falso := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1beta/models/gemini-prueba:generateContent" {
			t.Errorf("ruta=%s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("x-goog-api-key") != "clave-gemini" {
			t.Error("falta la cabecera x-goog-api-key")
		}
		var cuerpo struct {
			SystemInstruction struct {
				Parts []parteGemini `json:"parts"`
			} `json:"systemInstruction"`
			Contents []struct {
				Role  string        `json:"role"`
				Parts []parteGemini `json:"parts"`
			} `json:"contents"`
			GenerationConfig struct {
				ResponseMimeType string `json:"responseMimeType"`
			} `json:"generationConfig"`
		}
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Fatal(err)
		}
		if cuerpo.SystemInstruction.Parts[0].Text != "instrucciones" || cuerpo.Contents[0].Role != "user" ||
			cuerpo.Contents[0].Parts[0].Text != "un banano" || cuerpo.GenerationConfig.ResponseMimeType != "application/json" {
			t.Errorf("cuerpo=%+v", cuerpo)
		}
		// La forma de generateContent, con el texto partido en dos partes.
		_, _ = w.Write([]byte(`{"candidates": [{"content": {"parts": [{"text": "{\"entendido\": true, \"consumos\": "}, {"text": "[{\"alimento_id\": 2, \"cantidad_g\": 120}]}"}], "role": "model"}, "finishReason": "STOP", "index": 0}], "usageMetadata": {"promptTokenCount": 120, "candidatesTokenCount": 20, "totalTokenCount": 140}, "modelVersion": "gemini-prueba", "responseId": "abc"}`))
	}))
	defer falso.Close()

	texto, err := Gemini{URL: falso.URL, Clave: "clave-gemini", Modelo: "gemini-prueba"}.Completar(context.Background(), "instrucciones", "un banano")
	if err != nil {
		t.Fatal(err)
	}
	if texto != respuestaModelo {
		t.Fatalf("texto=%q", texto)
	}
}

func TestGeminiConClaveMalaDevuelveElMensajeDelProveedor(t *testing.T) {
	falso := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error": {"code": 400, "message": "API key not valid. Please pass a valid API key.", "status": "INVALID_ARGUMENT"}}`))
	}))
	defer falso.Close()

	_, err := Gemini{URL: falso.URL, Clave: "clave-mala", Modelo: "m"}.Completar(context.Background(), "i", "t")
	if err == nil || !strings.Contains(err.Error(), "gemini: respondió 400: API key not valid") {
		t.Fatalf("error=%v", err)
	}
}

func TestGroqEnviaLaPeticionYLeeElTexto(t *testing.T) {
	falso := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/openai/v1/chat/completions" {
			t.Errorf("ruta=%s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer clave-groq" {
			t.Error("falta la cabecera Authorization")
		}
		var cuerpo struct {
			Model          string        `json:"model"`
			Messages       []mensajeGroq `json:"messages"`
			ResponseFormat struct {
				Type string `json:"type"`
			} `json:"response_format"`
		}
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Fatal(err)
		}
		if cuerpo.Model != "llama-prueba" || len(cuerpo.Messages) != 2 || cuerpo.Messages[0].Role != "system" ||
			cuerpo.Messages[1].Content != "un banano" || cuerpo.ResponseFormat.Type != "json_object" {
			t.Errorf("cuerpo=%+v", cuerpo)
		}
		// La forma de chat/completions.
		respuesta, _ := json.Marshal(map[string]any{
			"id": "chatcmpl-1", "object": "chat.completion", "created": 1764500000, "model": "llama-prueba",
			"choices": []map[string]any{{"index": 0, "message": map[string]string{"role": "assistant", "content": respuestaModelo}, "finish_reason": "stop"}},
			"usage":   map[string]int{"prompt_tokens": 120, "completion_tokens": 20, "total_tokens": 140},
		})
		_, _ = w.Write(respuesta)
	}))
	defer falso.Close()

	texto, err := Groq{URL: falso.URL, Clave: "clave-groq", Modelo: "llama-prueba"}.Completar(context.Background(), "instrucciones", "un banano")
	if err != nil {
		t.Fatal(err)
	}
	if texto != respuestaModelo {
		t.Fatalf("texto=%q", texto)
	}
}

func TestGroqConClaveMalaDevuelveElMensajeDelProveedor(t *testing.T) {
	falso := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error": {"message": "Invalid API Key", "type": "invalid_request_error", "code": "invalid_api_key"}}`))
	}))
	defer falso.Close()

	_, err := Groq{URL: falso.URL, Clave: "clave-mala", Modelo: "m"}.Completar(context.Background(), "i", "t")
	if err == nil || !strings.Contains(err.Error(), "groq: respondió 401: Invalid API Key") {
		t.Fatalf("error=%v", err)
	}
}

func TestSinClaveNoSeLlamaAlProveedor(t *testing.T) {
	if _, err := (Gemini{}).Completar(context.Background(), "i", "t"); err == nil {
		t.Fatal("gemini sin clave debe fallar")
	}
	if _, err := (Groq{}).Completar(context.Background(), "i", "t"); err == nil {
		t.Fatal("groq sin clave debe fallar")
	}
}

func TestElegirConLaVariable(t *testing.T) {
	variables := func(valores map[string]string) func(string) string {
		return func(nombre string) string { return valores[nombre] }
	}
	m, err := Elegir(variables(map[string]string{}))
	if g, ok := m.(Gemini); err != nil || !ok || g.Modelo != modeloGemini || g.URL != urlGemini {
		t.Fatalf("sin variables: %#v %v; se esperaba Gemini por defecto", m, err)
	}
	m, err = Elegir(variables(map[string]string{"PROVEEDOR_IA": "Groq", "GROQ_API_KEY": "k", "GROQ_MODELO": "llama-3.1-8b-instant"}))
	if g, ok := m.(Groq); err != nil || !ok || g.Clave != "k" || g.Modelo != "llama-3.1-8b-instant" {
		t.Fatalf("groq: %#v %v", m, err)
	}
	if _, err := Elegir(variables(map[string]string{"PROVEEDOR_IA": "otro"})); err == nil {
		t.Fatal("un proveedor desconocido debe dar error al arrancar")
	}
}
