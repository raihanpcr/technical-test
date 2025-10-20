package dto

import "time"

type RegisterAdminRequest struct {
	Name     string `json:"name" validate:"required,min=3"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type LoginAdminRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// === RESPONSE DTOs ===
type AdminResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LoginResponse struct {
	Name  string `json:"name,omitempty" example:"John Doe"`              
	Email string `json:"email,omitempty" example:"john.doe@example.com"`  
	Token string `json:"token,omitempty" example:"eyJhbGciOiJIUzI1Ni..."`
}

// === BASE RESPONSE TEMPLATE ===
type BaseResponse struct {
	Status  int         `json:"status"`  // HTTP status code
	Message string      `json:"message"` // e.g. "success", "error"
	Data    interface{} `json:"data"`    // any payload
}