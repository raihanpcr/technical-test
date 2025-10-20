package admins

type AdminRepository interface {
	Create(admin Admin) (Admin, error)
	GetByEmail(email string) (Admin, error)
}