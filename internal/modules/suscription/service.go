package suscription

type Service interface {
	Create(s *Suscription) (*Suscription, error)
	GetByID(id uint, tenantID uint) (*Suscription, error)
	GetAll(tenantID uint) ([]Suscription, error)
	Update(id uint, tenantID uint, s *Suscription) (*Suscription, error)
	Delete(id uint, tenantID uint) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo}
}

func (sv *service) Create(s *Suscription) (*Suscription, error) {
	if err := sv.repo.Create(s); err != nil {
		return nil, err
	}
	return s, nil
}

func (sv *service) GetByID(id uint, tenantID uint) (*Suscription, error) {
	return sv.repo.GetByID(id, tenantID)
}

func (sv *service) GetAll(tenantID uint) ([]Suscription, error) {
	return sv.repo.GetAll(tenantID)
}

func (sv *service) Update(id uint, tenantID uint, s *Suscription) (*Suscription, error) {
	if err := sv.repo.Update(id, tenantID, s); err != nil {
		return nil, err
	}
	return sv.repo.GetByID(id, tenantID)
}

func (sv *service) Delete(id uint, tenantID uint) error {
	return sv.repo.Delete(id, tenantID)
}
