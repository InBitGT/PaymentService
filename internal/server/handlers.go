package server

import (
	"PaymentService/internal/modules/entitlements"
	"PaymentService/internal/modules/module_"
	"PaymentService/internal/modules/module_plan"
	"PaymentService/internal/modules/plan"
	"PaymentService/internal/modules/suscription"

	"gorm.io/gorm"
)

func NewHandlers(db *gorm.DB) *Handlers {
	planRepo := plan.NewRepository(db)
	planService := plan.NewService(planRepo)
	planHandler := plan.NewHandler(planService)

	moduleRepo := module_.NewRepository(db)
	moduleService := module_.NewService(moduleRepo)
	moduleHandler := module_.NewHandler(moduleService)

	mpRepo := module_plan.NewRepository(db)
	mpService := module_plan.NewService(mpRepo)
	mpHandler := module_plan.NewHandler(mpService)

	sRepo := suscription.NewRepository(db)
	sService := suscription.NewService(sRepo)
	sHandler := suscription.NewHandler(sService)

	entRepo := entitlements.NewRepository(db)
	entService := entitlements.NewService(entRepo)
	entHandler := entitlements.NewHandler(entService)

	return &Handlers{
		Plan:         planHandler,
		Module:       moduleHandler,
		ModulePlan:   mpHandler,
		Suscription:  sHandler,
		Entitlements: entHandler,
	}
}
