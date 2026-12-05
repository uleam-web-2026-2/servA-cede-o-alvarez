package asistente

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// modeloFalso responde lo que se le diga, tarda lo que se le diga o falla.
type modeloFalso struct {
	respuesta     string
	tarda         time.Duration
	err           error
	instrucciones string
	frase         string
}

func (m *modeloFalso) Completar(ctx context.Context, instrucciones, texto string) (string, error) {
	m.instrucciones, m.frase = instrucciones, texto
	if m.tarda > 0 {
		select {
		case <-time.After(m.tarda):
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return m.respuesta, m.err
}

func catalogo() ([]Alimento, error) {
	return []Alimento{
		{ID: 1, Nombre: "Avena", PorcionBaseG: 100},
		{ID: 2, Nombre: "Banano", PorcionBaseG: 100},
		{ID: 3, Nombre: "Pechuga de pollo", PorcionBaseG: 100},
	}, nil
}

func nuevo(m Modelo, espera time.Duration) *Asistente {
	a := Nuevo(m, catalogo, espera)
	a.ahora = func() time.Time { return time.Date(2026, 12, 6, 13, 30, 0, 0, time.UTC) }
	return a
}

func TestInterpretarUnaFraseBuena(t *testing.T) {
	m := &modeloFalso{respuesta: `{"entendido": true, "consumos": [{"alimento_id": 1, "cantidad_g": 40}, {"alimento_id": 2, "cantidad_g": 118.6}]}`}
	s, err := nuevo(m, time.Second).Interpretar(context.Background(), "  desayuné avena con un banano  ")
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Consumos) != 2 || s.Consumos[0].Nombre != "Avena" || s.Consumos[1].CantidadG != 119 {
		t.Fatalf("sugerencia=%+v", s)
	}
	if m.frase != "desayuné avena con un banano" {
		t.Fatalf("al modelo le llegó %q; solo debe recibir la frase, sin espacios de más", m.frase)
	}
}

func TestAceptaJSONEntreCercasDeMarkdown(t *testing.T) {
	m := &modeloFalso{respuesta: "```json\n{\"entendido\": true, \"consumos\": [{\"alimento_id\": 3, \"cantidad_g\": 150}]}\n```"}
	s, err := nuevo(m, time.Second).Interpretar(context.Background(), "almorcé pollo")
	if err != nil || len(s.Consumos) != 1 {
		t.Fatalf("sugerencia=%+v error=%v", s, err)
	}
}

func TestLoQueInventaElModeloNoPasa(t *testing.T) {
	malas := map[string]string{
		"no es JSON":          "claro, aquí tienes tu respuesta",
		"no entendió":         `{"entendido": false, "consumos": []}`,
		"alimento inventado":  `{"entendido": true, "consumos": [{"alimento_id": 99, "cantidad_g": 100}]}`,
		"cantidad absurda":    `{"entendido": true, "consumos": [{"alimento_id": 1, "cantidad_g": 9000}]}`,
		"cantidad cero":       `{"entendido": true, "consumos": [{"alimento_id": 1, "cantidad_g": 0}]}`,
		"alimento repetido":   `{"entendido": true, "consumos": [{"alimento_id": 1, "cantidad_g": 40}, {"alimento_id": 1, "cantidad_g": 60}]}`,
		"demasiados consumos": `{"entendido": true, "consumos": [` + strings.Repeat(`{"alimento_id": 1, "cantidad_g": 10},`, MaxConsumos) + `{"alimento_id": 2, "cantidad_g": 10}]}`,
	}
	for nombre, respuesta := range malas {
		_, err := nuevo(&modeloFalso{respuesta: respuesta}, time.Second).Interpretar(context.Background(), "comí algo")
		if !errors.Is(err, ErrNoEntendio) {
			t.Errorf("%s: error=%v; se esperaba ErrNoEntendio", nombre, err)
		}
	}
}

func TestFraseVaciaOLargaNoLlamaAlModelo(t *testing.T) {
	for _, frase := range []string{"   ", strings.Repeat("a", MaxLetras+1)} {
		m := &modeloFalso{}
		_, err := nuevo(m, time.Second).Interpretar(context.Background(), frase)
		if !errors.Is(err, ErrFraseInvalida) || m.instrucciones != "" {
			t.Fatalf("error=%v; una frase inválida no debe llegar al modelo", err)
		}
	}
}

func TestSiElModeloTardaSeCortaATiempo(t *testing.T) {
	inicio := time.Now()
	_, err := nuevo(&modeloFalso{tarda: 30 * time.Second}, 200*time.Millisecond).Interpretar(context.Background(), "comí avena")
	if !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("error=%v; se esperaba ErrNoDisponible", err)
	}
	if transcurrido := time.Since(inicio); transcurrido > time.Second {
		t.Fatalf("tardó %v; tenía que cortar cerca de los 200 ms", transcurrido)
	}
}

func TestSiElModeloFallaNoEstaDisponible(t *testing.T) {
	_, err := nuevo(&modeloFalso{err: errors.New("gemini: respondió 400: API key not valid")}, time.Second).Interpretar(context.Background(), "comí avena")
	if !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("error=%v; se esperaba ErrNoDisponible", err)
	}
}

func TestAlModeloVaElCatalogoYLaHoraDeEcuador(t *testing.T) {
	m := &modeloFalso{respuesta: `{"entendido": true, "consumos": [{"alimento_id": 2, "cantidad_g": 120}]}`}
	if _, err := nuevo(m, time.Second).Interpretar(context.Background(), "un banano"); err != nil {
		t.Fatal(err)
	}
	for _, debe := range []string{"- 1: Avena, 100 g", "- 3: Pechuga de pollo, 100 g", "6 December 2026, 08:30", "JSON"} {
		if !strings.Contains(m.instrucciones, debe) {
			t.Errorf("las instrucciones no tienen %q", debe)
		}
	}
}
