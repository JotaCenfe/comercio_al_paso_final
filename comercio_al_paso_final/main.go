package main

import (
	"log"
	"net/http"

	"comercio-al-paso/handlers"
	"comercio-al-paso/store"
)

func main() {
	ds := store.NewDataStore()
	api := &handlers.API{DS: ds}
	mux := http.NewServeMux()
	api.RegisterRoutes(mux)

	log.Println("Servidor Comercio al Paso iniciado en http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
