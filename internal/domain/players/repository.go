package players

type PlayerRepository interface {
	Create(player Player) (Player, error)
	GetByTeam(teamID uint) ([]Player, error)
	Update(player Player) (Player, error)
	Delete(id uint) error
}