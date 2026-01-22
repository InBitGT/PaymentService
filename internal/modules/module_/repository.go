package module_

import "gorm.io/gorm"

type Repository interface {
	Create(m *Module) error
	GetByID(id uint) (*Module, error)
	GetAll() ([]Module, error)
	Update(id uint, m *Module) error
	Delete(id uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) Create(m *Module) error {
	return r.db.Create(m).Error
}

func (r *repository) GetByID(id uint) (*Module, error) {
	var m Module
	if err := r.db.Where("id_module = ?", id).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *repository) GetAll() ([]Module, error) {
	var list []Module
	if err := r.db.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *repository) Update(id uint, m *Module) error {
	return r.db.Model(&Module{}).Where("id_module = ?", id).Updates(m).Error
}

func (r *repository) Delete(id uint) error {
	return r.db.Where("id_module = ?", id).Delete(&Module{}).Error
}
