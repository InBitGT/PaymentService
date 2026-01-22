package plan

import "gorm.io/gorm"

type Repository interface {
	Create(p *Plan) error
	GetByID(id uint) (*Plan, error)
	GetAll() ([]Plan, error)
	Update(id uint, p *Plan) error
	Delete(id uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) Create(p *Plan) error {
	return r.db.Create(p).Error
}

func (r *repository) GetByID(id uint) (*Plan, error) {
	var p Plan
	if err := r.db.Where("id_plan = ?", id).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *repository) GetAll() ([]Plan, error) {
	var list []Plan
	if err := r.db.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *repository) Update(id uint, p *Plan) error {
	return r.db.Model(&Plan{}).Where("id_plan = ?", id).Updates(p).Error
}

func (r *repository) Delete(id uint) error {
	return r.db.Where("id_plan = ?", id).Delete(&Plan{}).Error
}
