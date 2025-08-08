package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/go-kit/kit/log"
)

type Resourse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func main() {
	logger := log.NewJSONLogger(log.NewSyncWriter(os.Stdout))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Manejadores request y response
		var resource Resourse
		var resources []Resourse
		switch r.Method {
		case "GET":
			//Retorna todos los recursos
			json.NewEncoder(w).Encode(resources)
		case "POST":
			// Crear nuevo recurso

			err := json.NewDecoder(r.Body).Decode(&resource)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			resources = append(resources, resource)
			w.WriteHeader(http.StatusCreated)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	logger.Log("level", "info", "msg", "Servicio ejecutandose")
	fmt.Println("Escucha en http://localhost:8080")
	http.ListenAndServe(":8080", nil)

}
