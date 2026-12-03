// Package dto berfungsi untuk register request dto
package dto

// RegisterRequestDTO digunakan sebagai variable untuk request dto
type RegisterRequestDTO struct {
	PhoneNumber string `json:"phone_number" binding:"required,e164"`
}
