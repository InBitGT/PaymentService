package plan

type Service interface {
	Create(p *Plan) (*Plan, error)
	GetByID(id uint) (*Plan, error)
	GetAll() ([]Plan, error)
	Update(id uint, p *Plan) (*Plan, error)
	Delete(id uint) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo}
}

func (s *service) Create(p *Plan) (*Plan, error) {
	if err := s.repo.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *service) GetByID(id uint) (*Plan, error) {
	return s.repo.GetByID(id)
}

func (s *service) GetAll() ([]Plan, error) {
	return s.repo.GetAll()
}

func (s *service) Update(id uint, p *Plan) (*Plan, error) {
	if err := s.repo.Update(id, p); err != nil {
		return nil, err
	}
	return s.repo.GetByID(id)
}

func (s *service) Delete(id uint) error {
	return s.repo.Delete(id)
}
