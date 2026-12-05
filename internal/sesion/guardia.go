package sesion

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type clave struct{}

func De(r *http.Request) (Sesion, bool) {
	return DeContexto(r.Context())
}

// ConSesion guarda la sesión en un contexto, como lo hace el guardia. Sirve a
// las pruebas de quien lee la sesión desde el contexto.
func ConSesion(ctx context.Context, s Sesion) context.Context {
	return context.WithValue(ctx, clave{}, s)
}

// DeContexto lee la sesión que dejó el guardia, para quien solo tiene el
// contexto (por ejemplo, los resolvedores de GraphQL).
func DeContexto(ctx context.Context) (Sesion, bool) {
	s, ok := ctx.Value(clave{}).(Sesion)
	return s, ok
}

func (t *Tokens) Autenticar(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		texto, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			responder(w, http.StatusUnauthorized, "falta el token: inicie sesión en POST /login")
			return
		}
		s, err := t.Leer(texto)
		if errors.Is(err, ErrVencido) {
			responder(w, http.StatusUnauthorized, "el token está vencido: inicie sesión otra vez")
			return
		}
		if err != nil {
			responder(w, http.StatusUnauthorized, "el token no es válido")
			return
		}
		ctx := context.WithValue(r.Context(), clave{}, s)
		siguiente.ServeHTTP(w, r.WithContext(ctx))
	})
}

func SoloRol(rol string) func(http.Handler) http.Handler {
	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s, ok := De(r)
			if !ok || s.Rol != rol {
				responder(w, http.StatusForbidden, "solo el rol "+rol+" puede hacer esto")
				return
			}
			siguiente.ServeHTTP(w, r)
		})
	}
}

func responder(w http.ResponseWriter, codigo int, mensaje string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": mensaje})
}
