package module_plan

type Service interface {
	Create(mp *ModulePlan) (*ModulePlan, error)
	GetByID(id uint) (*ModulePlan, error)
	GetAll() ([]ModulePlan, error)
	Update(id uint, mp *ModulePlan) (*ModulePlan, error)
	Delete(id uint) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo}
}

func (s *service) Create(mp *ModulePlan) (*ModulePlan, error) {
	if err := s.repo.Create(mp); err != nil {
		return nil, err
	}
	return mp, nil
}

func (s *service) GetByID(id uint) (*ModulePlan, error) {
	return s.repo.GetByID(id)
}

func (s *service) GetAll() ([]ModulePlan, error) {
	return s.repo.GetAll()
}

func (s *service) Update(id uint, mp *ModulePlan) (*ModulePlan, error) {
	if err := s.repo.Update(id, mp); err != nil {
		return nil, err
	}
	return s.repo.GetByID(id)
}

func (s *service) Delete(id uint) error {
	return s.repo.Delete(id)
}
