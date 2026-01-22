package module_

import (
	"PaymentService/internal/middleware"

	"github.com/gorilla/mux"
)

func SetupModuleRoutes(api *mux.Router, handler *Handler) {
	md := api.PathPrefix("/modules").Subrouter()

	protected := md.NewRoute().Subrouter()
	protected.Use(middleware.JWTMiddleware)

	protected.HandleFunc("", handler.Create).Methods("POST")
	protected.HandleFunc("", handler.GetAll).Methods("GET")
	protected.HandleFunc("/{id}", handler.GetByID).Methods("GET")
	protected.HandleFunc("/{id}", handler.Update).Methods("PUT")
	protected.HandleFunc("/{id}", handler.Delete).Methods("DELETE")
}
