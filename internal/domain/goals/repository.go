package goals

type GoalRepository interface {
	Create(goal Goal) (Goal, error)
	GetByMatchID(matchID uint) ([]Goal, error)
	Delete(id uint) error
}