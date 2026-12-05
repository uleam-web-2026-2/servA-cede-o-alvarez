// Package asistente convierte una frase de la persona («desayuné dos huevos y
// un banano») en consumos sugeridos del catálogo, usando un modelo de IA.
// No guarda nada: la persona revisa la sugerencia y la confirma con el
// POST /consumos de siempre.
//
// El negocio solo conoce la interfaz Modelo. Quién responde (Gemini, Groq u
// otro) lo decide main.go con internal/modelos; este paquete no se toca para
// cambiar de proveedor.
package asistente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// Modelo es lo único que el negocio sabe de la IA: recibe qué hacer y la frase,
// y devuelve el texto que respondió el modelo.
type Modelo interface {
	Completar(ctx context.Context, instrucciones, texto string) (string, error)
}

// Alimento es lo que el modelo necesita del catálogo: con qué número elegirlo.
type Alimento struct {
	ID           uint
	Nombre       string
	PorcionBaseG float64
}

// Catalogo devuelve los alimentos reales. Lo pasa main.go desde el servicio de seguimiento.
type Catalogo func() ([]Alimento, error)

var (
	// ErrFraseInvalida: vacía o demasiado larga; no se llama al modelo.
	ErrFraseInvalida = errors.New("la frase está vacía o es demasiado larga")
	// ErrNoEntendio: el modelo respondió algo que no es un consumo válido del catálogo.
	ErrNoEntendio = errors.New("no se pudo interpretar la frase")
	// ErrNoDisponible: el modelo falló o tardó más de lo permitido.
	ErrNoDisponible = errors.New("el modelo no está disponible")
)

// Límites de la sugerencia. Lo que dice el modelo no se cree sin revisar.
const (
	MaxLetras    = 300
	MaxConsumos  = 8
	MaxGramos    = 2000.0
	zonaEcuador  = -5 * 60 * 60
	formatoFecha = "Monday 2 January 2006, 15:04"
)

// Ecuador continental no cambia de hora. La imagen distroless no trae la base
// de zonas horarias, así que time.LoadLocation fallaría dentro del contenedor.
var ecuador = time.FixedZone("Ecuador", zonaEcuador)

// Consumo es un alimento sugerido con su cantidad, listo para POST /consumos.
type Consumo struct {
	AlimentoID uint    `json:"alimento_id"`
	Nombre     string  `json:"nombre"`
	CantidadG  float64 `json:"cantidad_g"`
}

// Sugerencia es lo que devuelve la API: la persona la revisa antes de guardar.
type Sugerencia struct {
	Consumos []Consumo `json:"consumos"`
}

type Asistente struct {
	modelo   Modelo
	catalogo Catalogo
	espera   time.Duration
	ahora    func() time.Time
}

// Nuevo arma el asistente. espera es el tiempo máximo que se le da al modelo.
func Nuevo(modelo Modelo, catalogo Catalogo, espera time.Duration) *Asistente {
	return &Asistente{modelo: modelo, catalogo: catalogo, espera: espera, ahora: time.Now}
}

// Interpretar revisa la frase, llama al modelo con tiempo límite y revisa lo que respondió.
func (a *Asistente) Interpretar(ctx context.Context, frase string) (Sugerencia, error) {
	frase = strings.TrimSpace(frase)
	if frase == "" || len([]rune(frase)) > MaxLetras {
		return Sugerencia{}, ErrFraseInvalida
	}
	alimentos, err := a.catalogo()
	if err != nil {
		return Sugerencia{}, fmt.Errorf("leer el catálogo: %w", err)
	}
	if len(alimentos) == 0 {
		return Sugerencia{}, ErrNoEntendio
	}

	ctx, cancelar := context.WithTimeout(ctx, a.espera)
	defer cancelar()
	texto, err := a.modelo.Completar(ctx, instrucciones(alimentos, a.ahora()), frase)
	if err != nil {
		return Sugerencia{}, fmt.Errorf("%w: %v", ErrNoDisponible, err)
	}
	return leer(texto, alimentos)
}

// instrucciones dice al modelo lo que no puede adivinar: el catálogo con sus
// números, la hora en Ecuador y el formato exacto de la respuesta.
func instrucciones(alimentos []Alimento, ahora time.Time) string {
	var b strings.Builder
	b.WriteString("Eres el asistente de NutriBalance, una aplicación de seguimiento nutricional. ")
	b.WriteString("La persona describe en español lo que comió. Tu trabajo es convertirlo en consumos del catálogo.\n\n")
	fmt.Fprintf(&b, "Ahora en Ecuador es %s.\n\n", ahora.In(ecuador).Format(formatoFecha))
	b.WriteString("Catálogo (número: nombre, porción base):\n")
	for _, a := range alimentos {
		fmt.Fprintf(&b, "- %d: %s, %g g\n", a.ID, a.Nombre, a.PorcionBaseG)
	}
	fmt.Fprintf(&b, `
Reglas:
- Usa solo números del catálogo. Si un alimento de la frase no está en el catálogo, no lo incluyas.
- Convierte cada cantidad a gramos (cantidad_g). Si la persona no da gramos, estima con porciones caseras habituales (una unidad, una taza, un plato).
- Cada alimento aparece una sola vez; si se repite, suma las cantidades.
- Como máximo %d consumos y cada uno entre 1 y %g gramos.
- Si la frase no describe comida, o ningún alimento está en el catálogo, responde entendido false y consumos vacío.

Responde solo con un objeto JSON, sin texto antes ni después, con esta forma exacta:
{"entendido": true, "consumos": [{"alimento_id": 2, "cantidad_g": 120}]}
`, MaxConsumos, MaxGramos)
	return b.String()
}

// leer revisa la respuesta del modelo con las mismas reglas que valida la API
// al guardar un consumo: alimento existente y cantidad mayor que cero.
func leer(texto string, alimentos []Alimento) (Sugerencia, error) {
	var respuesta struct {
		Entendido bool `json:"entendido"`
		Consumos  []struct {
			AlimentoID uint    `json:"alimento_id"`
			CantidadG  float64 `json:"cantidad_g"`
		} `json:"consumos"`
	}
	if err := json.Unmarshal([]byte(sinCercas(texto)), &respuesta); err != nil {
		return Sugerencia{}, fmt.Errorf("%w: no es JSON", ErrNoEntendio)
	}
	if !respuesta.Entendido || len(respuesta.Consumos) == 0 {
		return Sugerencia{}, fmt.Errorf("%w: no reconoció alimentos", ErrNoEntendio)
	}
	if len(respuesta.Consumos) > MaxConsumos {
		return Sugerencia{}, fmt.Errorf("%w: demasiados consumos", ErrNoEntendio)
	}
	nombres := make(map[uint]string, len(alimentos))
	for _, a := range alimentos {
		nombres[a.ID] = a.Nombre
	}
	vistos := map[uint]bool{}
	sugerencia := Sugerencia{Consumos: make([]Consumo, 0, len(respuesta.Consumos))}
	for _, c := range respuesta.Consumos {
		nombre, existe := nombres[c.AlimentoID]
		switch {
		case !existe:
			return Sugerencia{}, fmt.Errorf("%w: alimento %d inventado", ErrNoEntendio, c.AlimentoID)
		case vistos[c.AlimentoID]:
			return Sugerencia{}, fmt.Errorf("%w: alimento %d repetido", ErrNoEntendio, c.AlimentoID)
		case math.IsNaN(c.CantidadG) || c.CantidadG < 1 || c.CantidadG > MaxGramos:
			return Sugerencia{}, fmt.Errorf("%w: cantidad %v fuera de rango", ErrNoEntendio, c.CantidadG)
		}
		vistos[c.AlimentoID] = true
		sugerencia.Consumos = append(sugerencia.Consumos, Consumo{
			AlimentoID: c.AlimentoID,
			Nombre:     nombre,
			CantidadG:  math.Round(c.CantidadG),
		})
	}
	return sugerencia, nil
}

// sinCercas quita las cercas de Markdown (```json … ```) que algunos modelos
// agregan aunque se les pida solo JSON.
func sinCercas(texto string) string {
	t := strings.TrimSpace(texto)
	if !strings.HasPrefix(t, "```") {
		return t
	}
	if salto := strings.IndexByte(t, '\n'); salto >= 0 {
		t = t[salto+1:]
	}
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(t), "```"))
}
