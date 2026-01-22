package suscription

import (
	"PaymentService/internal/middleware"

	"github.com/gorilla/mux"
)

func SetupSuscriptionRoutes(api *mux.Router, handler *Handler) {
	sc := api.PathPrefix("/suscriptions").Subrouter()

	protected := sc.NewRoute().Subrouter()
	protected.Use(middleware.JWTMiddleware)

	protected.HandleFunc("", handler.Create).Methods("POST")
	protected.HandleFunc("", handler.GetAll).Methods("GET")
	protected.HandleFunc("/{id}", handler.GetByID).Methods("GET")
	protected.HandleFunc("/{id}", handler.Update).Methods("PUT")
	protected.HandleFunc("/{id}", handler.Delete).Methods("DELETE")
}
