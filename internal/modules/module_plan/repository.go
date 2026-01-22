package module_plan

import "gorm.io/gorm"

type Repository interface {
	Create(mp *ModulePlan) error
	GetByID(id uint) (*ModulePlan, error)
	GetAll() ([]ModulePlan, error)
	Update(id uint, mp *ModulePlan) error
	Delete(id uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) validateRefs(mp *ModulePlan) error {
	// validar plan
	var planCnt int64
	if err := r.db.Table("plan").Where("id_plan = ?", mp.PlanID).Count(&planCnt).Error; err != nil {
		return err
	}
	if planCnt == 0 {
		return gorm.ErrRecordNotFound
	}

	// validar module
	var modCnt int64
	if err := r.db.Table("module").Where("id_module = ?", mp.ModuleID).Count(&modCnt).Error; err != nil {
		return err
	}
	if modCnt == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *repository) Create(mp *ModulePlan) error {
	if err := r.validateRefs(mp); err != nil {
		return err
	}
	return r.db.Create(mp).Error
}

func (r *repository) GetByID(id uint) (*ModulePlan, error) {
	var mp ModulePlan
	if err := r.db.Where("id_module_plan = ?", id).First(&mp).Error; err != nil {
		return nil, err
	}
	return &mp, nil
}

func (r *repository) GetAll() ([]ModulePlan, error) {
	var list []ModulePlan
	if err := r.db.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *repository) Update(id uint, mp *ModulePlan) error {
	if err := r.validateRefs(mp); err != nil {
		return err
	}
	return r.db.Model(&ModulePlan{}).Where("id_module_plan = ?", id).Updates(mp).Error
}

func (r *repository) Delete(id uint) error {
	return r.db.Where("id_module_plan = ?", id).Delete(&ModulePlan{}).Error
}
