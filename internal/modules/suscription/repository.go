package suscription

import "gorm.io/gorm"

type Repository interface {
	Create(s *Suscription) error
	GetByID(id uint, tenantID uint) (*Suscription, error)
	GetAll(tenantID uint) ([]Suscription, error)
	Update(id uint, tenantID uint, s *Suscription) error
	Delete(id uint, tenantID uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) validatePlan(planID uint) error {
	var cnt int64
	if err := r.db.Table("plan").Where("id_plan = ?", planID).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *repository) Create(s *Suscription) error {
	if err := r.validatePlan(s.PlanID); err != nil {
		return err
	}
	return r.db.Create(s).Error
}

func (r *repository) GetByID(id uint, tenantID uint) (*Suscription, error) {
	var s Suscription
	if err := r.db.Where("id_suscription = ? AND tenant_id = ?", id, tenantID).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *repository) GetAll(tenantID uint) ([]Suscription, error) {
	var list []Suscription
	if err := r.db.Where("tenant_id = ?", tenantID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *repository) Update(id uint, tenantID uint, s *Suscription) error {
	if err := r.validatePlan(s.PlanID); err != nil {
		return err
	}
	return r.db.Model(&Suscription{}).
		Where("id_suscription = ? AND tenant_id = ?", id, tenantID).
		Updates(s).Error
}

func (r *repository) Delete(id uint, tenantID uint) error {
	return r.db.Where("id_suscription = ? AND tenant_id = ?", id, tenantID).Delete(&Suscription{}).Error
}
