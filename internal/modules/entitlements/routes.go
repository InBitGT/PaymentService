package entitlements

import (
	"PaymentService/internal/middleware"

	"github.com/gorilla/mux"
)

func SetupEntitlementsRoutes(api *mux.Router, handler *Handler) {
	en := api.PathPrefix("/entitlements").Subrouter()

	protected := en.NewRoute().Subrouter()
	protected.Use(middleware.JWTMiddleware)

	protected.HandleFunc("", handler.Get).Methods("GET")
}
