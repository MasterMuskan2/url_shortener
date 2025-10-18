package router

import (
	"url/controller"

	"github.com/gorilla/mux"
)

func Router() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/urls", controller.GetAllUrl).Methods("GET")
	r.HandleFunc("/url", controller.ShortenUrl).Methods("POST")

	return r
}
