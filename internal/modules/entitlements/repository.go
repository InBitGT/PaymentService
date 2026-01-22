package entitlements

import (
	"time"

	"gorm.io/gorm"
)

type ActiveSuscriptionRow struct {
	ID         uint
	TenantID   uint
	PlanID     uint
	AStartedAt time.Time
	RenewAt    time.Time
	EndAt      time.Time
}

type PlanRow struct {
	ID   uint
	Name string
}

type ModuleRow struct {
	ID          uint
	Name        string
	Description string
}

type Repository interface {
	GetActiveSuscription(tenantID uint) (*ActiveSuscriptionRow, error)
	GetPlan(planID uint) (*PlanRow, error)
	GetModulesByPlan(planID uint) ([]ModuleRow, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) GetActiveSuscription(tenantID uint) (*ActiveSuscriptionRow, error) {
	var row ActiveSuscriptionRow
	err := r.db.Table("suscription").
		Select("id_suscription as id, tenant_id, plan_id, astarted_at, renew_at, end_at").
		Where("tenant_id = ? AND status = true", tenantID).
		Order("id_suscription desc").
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *repository) GetPlan(planID uint) (*PlanRow, error) {
	var p PlanRow
	err := r.db.Table("plan").
		Select("id_plan as id, name").
		Where("id_plan = ?", planID).
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *repository) GetModulesByPlan(planID uint) ([]ModuleRow, error) {
	var list []ModuleRow
	err := r.db.Table("module m").
		Select("m.id_module as id, m.name, m.description").
		Joins("JOIN module_plan mp ON mp.module_id = m.id_module").
		Where("mp.plan_id = ? AND mp.status = true AND m.status = true", planID).
		Order("m.id_module asc").
		Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}
