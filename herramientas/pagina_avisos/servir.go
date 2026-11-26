// Command servir publica index.html en http://localhost:5173, que es el único
// origen que nuestra API permite en CORS y en /ws.
//
//	cd herramientas/pagina_avisos && go run servir.go
package main

import (
	_ "embed"
	"log"
	"net/http"
)

//go:embed index.html
var pagina []byte

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(pagina)
	})
	log.Println("abra http://localhost:5173 en el navegador")
	log.Fatal(http.ListenAndServe("localhost:5173", nil))
}
