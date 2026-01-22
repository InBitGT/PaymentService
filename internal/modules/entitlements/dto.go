package entitlements

import (
	"time"
)

type EntitlementsResponse struct {
	TenantID      uint        `json:"tenant_id"`
	PlanID        uint        `json:"plan_id"`
	PlanName      string      `json:"plan_name"`
	SuscriptionID uint        `json:"suscription_id"`
	AStartedAt    time.Time   `json:"astarted_at"`
	RenewAt       time.Time   `json:"renew_at"`
	EndAt         time.Time   `json:"end_at"`
	Modules       []ModuleOut `json:"modules"`
}

type ModuleOut struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}
