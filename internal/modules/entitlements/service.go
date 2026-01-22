package entitlements

import (
	"gorm.io/gorm"
)

type Service interface {
	GetEntitlements(tenantID uint) (*EntitlementsResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo}
}

func (s *service) GetEntitlements(tenantID uint) (*EntitlementsResponse, error) {
	sub, err := s.repo.GetActiveSuscription(tenantID)
	if err != nil {
		return nil, err
	}

	plan, err := s.repo.GetPlan(sub.PlanID)
	if err != nil {
		return nil, err
	}

	modRows, err := s.repo.GetModulesByPlan(sub.PlanID)
	if err != nil {
		return nil, err
	}

	out := &EntitlementsResponse{
		TenantID:      sub.TenantID,
		PlanID:        sub.PlanID,
		PlanName:      plan.Name,
		SuscriptionID: sub.ID,
		AStartedAt:    sub.AStartedAt,
		RenewAt:       sub.RenewAt,
		EndAt:         sub.EndAt,
		Modules:       make([]ModuleOut, 0, len(modRows)),
	}

	for _, m := range modRows {
		out.Modules = append(out.Modules, ModuleOut{
			ID:          m.ID,
			Name:        m.Name,
			Description: m.Description,
		})
	}

	return out, nil
}

// helper para detectar “no hay suscripción activa”
func IsNotFound(err error) bool {
	return err == gorm.ErrRecordNotFound
}
