package plan

import (
	"PaymentService/internal/middleware"

	"github.com/gorilla/mux"
)

func SetupPlanRoutes(api *mux.Router, handler *Handler) {
	pl := api.PathPrefix("/plans").Subrouter()

	protected := pl.NewRoute().Subrouter()
	protected.Use(middleware.JWTMiddleware)

	protected.HandleFunc("", handler.Create).Methods("POST")
	protected.HandleFunc("", handler.GetAll).Methods("GET")
	protected.HandleFunc("/{id}", handler.GetByID).Methods("GET")
	protected.HandleFunc("/{id}", handler.Update).Methods("PUT")
	protected.HandleFunc("/{id}", handler.Delete).Methods("DELETE")
}
