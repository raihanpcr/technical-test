package teams

type TeamRepository interface {
	GetAll() ([]Team, error)
	Create(team Team) (Team, error)
	GetByID(id uint) (Team, error)
	Update(team Team) (Team, error)
	Delete(id uint) error
}