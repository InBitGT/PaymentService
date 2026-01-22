package server

import (
	"PaymentService/internal/modules/entitlements"
	"PaymentService/internal/modules/module_"
	"PaymentService/internal/modules/module_plan"
	"PaymentService/internal/modules/plan"
	"PaymentService/internal/modules/suscription"
)

func (h *Handlers) GetPlanHandler() *plan.Handler {
	return h.Plan
}

func (h *Handlers) GetModuleHandler() *module_.Handler {
	return h.Module
}

func (h *Handlers) GetModulePlanHandler() *module_plan.Handler {
	return h.ModulePlan
}

func (h *Handlers) GetSuscriptionHandler() *suscription.Handler {
	return h.Suscription
}

func (h *Handlers) GetEntitlementsHandler() *entitlements.Handler {
	return h.Entitlements
}
