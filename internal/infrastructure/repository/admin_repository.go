package repository

import (
	"fmt"
	"technical-test/internal/domain/admins"

	"gorm.io/gorm"
)

type adminRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) admins.AdminRepository {
	return &adminRepository{db}
}

func (r *adminRepository) Create(admin admins.Admin) (admins.Admin, error) {
	err := r.db.Create(&admin).Error
	return admin, err
}

func (r *adminRepository) GetByEmail(email string) (admins.Admin, error) {
	var admin admins.Admin
	err := r.db.Where("email = ?", email).First(&admin).Error
	if err != nil {
		return admins.Admin{}, fmt.Errorf("admin with email %s not found", email)
	}
	return admin, nil
}