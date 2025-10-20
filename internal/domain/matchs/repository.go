package matchs

type MatchRepository interface {
	Create(match Match) (Match, error)
	GetAll() ([]Match, error)
	GetByID(id uint) (Match, error)
	Update(match Match) (Match, error)
	Delete(id uint) error
}