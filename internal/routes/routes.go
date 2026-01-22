package routes

import (
	"PaymentService/internal/middleware"
	"PaymentService/internal/modules/entitlements"
	"PaymentService/internal/modules/module_"
	"PaymentService/internal/modules/module_plan"
	"PaymentService/internal/modules/plan"
	"PaymentService/internal/modules/suscription"

	"github.com/gorilla/mux"
)

type RouteHandlers interface {
	GetPlanHandler() *plan.Handler
	GetModuleHandler() *module_.Handler
	GetModulePlanHandler() *module_plan.Handler
	GetSuscriptionHandler() *suscription.Handler
	GetEntitlementsHandler() *entitlements.Handler
}

func SetupRoutes(router *mux.Router, handlers RouteHandlers) {
	router.Use(middleware.ContentTypeJSON)
	router.Use(middleware.Logger)
	router.Use(middleware.Recovery)

	api := router.PathPrefix("/api").Subrouter()

	plan.SetupPlanRoutes(api, handlers.GetPlanHandler())
	module_.SetupModuleRoutes(api, handlers.GetModuleHandler())
	module_plan.SetupModulePlanRoutes(api, handlers.GetModulePlanHandler())
	suscription.SetupSuscriptionRoutes(api, handlers.GetSuscriptionHandler())
	entitlements.SetupEntitlementsRoutes(api, handlers.GetEntitlementsHandler())
}
