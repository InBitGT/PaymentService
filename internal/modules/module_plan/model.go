package module_plan

import "time"

type ModulePlan struct {
	ID        uint      `json:"id" gorm:"primaryKey;autoIncrement;column:id_module_plan"`
	ModuleID  uint      `json:"module_id" gorm:"column:module_id;not null;index"`
	PlanID    uint      `json:"plan_id" gorm:"column:plan_id;not null;index"`
	Status    bool      `json:"status" gorm:"type:boolean;default:true"`
	CreatedAt time.Time `json:"created_at" gorm:"type:timestamptz;autoCreateTime"`
	UpdatedAt time.Time `json:"update_at" gorm:"column:update_at;type:timestamptz;autoUpdateTime"`
}

func (ModulePlan) TableName() string { return "module_plan" }
