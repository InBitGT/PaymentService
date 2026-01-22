package module_

type Service interface {
	Create(m *Module) (*Module, error)
	GetByID(id uint) (*Module, error)
	GetAll() ([]Module, error)
	Update(id uint, m *Module) (*Module, error)
	Delete(id uint) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo}
}

func (s *service) Create(m *Module) (*Module, error) {
	if err := s.repo.Create(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *service) GetByID(id uint) (*Module, error) {
	return s.repo.GetByID(id)
}

func (s *service) GetAll() ([]Module, error) {
	return s.repo.GetAll()
}

func (s *service) Update(id uint, m *Module) (*Module, error) {
	if err := s.repo.Update(id, m); err != nil {
		return nil, err
	}
	return s.repo.GetByID(id)
}

func (s *service) Delete(id uint) error {
	return s.repo.Delete(id)
}
