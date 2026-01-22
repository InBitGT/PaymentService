package server

import (
	"PaymentService/internal/modules/entitlements"
	"PaymentService/internal/modules/module_"
	"PaymentService/internal/modules/module_plan"
	"PaymentService/internal/modules/plan"
	"PaymentService/internal/modules/suscription"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type Server struct {
	Router *mux.Router
	DB     *gorm.DB
}

type Handlers struct {
	Plan         *plan.Handler
	Module       *module_.Handler
	ModulePlan   *module_plan.Handler
	Suscription  *suscription.Handler
	Entitlements *entitlements.Handler
}
