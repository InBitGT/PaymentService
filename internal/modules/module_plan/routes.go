package module_plan

import (
	"PaymentService/internal/middleware"

	"github.com/gorilla/mux"
)

func SetupModulePlanRoutes(api *mux.Router, handler *Handler) {
	mp := api.PathPrefix("/module-plans").Subrouter()

	protected := mp.NewRoute().Subrouter()
	protected.Use(middleware.JWTMiddleware)

	protected.HandleFunc("", handler.Create).Methods("POST")
	protected.HandleFunc("", handler.GetAll).Methods("GET")
	protected.HandleFunc("/{id}", handler.GetByID).Methods("GET")
	protected.HandleFunc("/{id}", handler.Update).Methods("PUT")
	protected.HandleFunc("/{id}", handler.Delete).Methods("DELETE")
}
