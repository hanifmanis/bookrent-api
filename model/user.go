package model

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// cleanText membuang spasi di awal/akhir, menolak teks kosong atau hanya spasi,
// dan validasi max char.
func cleanText(field, value string, maxLen int) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("%s tidak boleh kosong atau hanya berisi spasi", field)
	}
	if maxLen > 0 && utf8.RuneCountInString(value) > maxLen {
		return "", fmt.Errorf("%s maksimal %d karakter", field, maxLen)
	}
	return value, nil
}

// Request body -> { name, email, password, phone, address }
type AuthInputRegister struct {
	Name     string `json:"name" binding:"required" example:"Cepy Ramdhani Fandi"`
	Email    string `json:"email" binding:"required,email" example:"cepy@mail.com"`
	Password string `json:"password" binding:"required,min=6,max=72" example:"password123"`
	Phone    string `json:"phone" binding:"required,min=9,max=15"`
	Address  string `json:"address" binding:"required"`
}

// Validate input (trim, email lowercase) dan validasi
// yang tidak bisa dicakup oleh tag binding.
func (r *AuthInputRegister) Validate() error {
	var err error
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	if strings.TrimSpace(r.Password) == "" {
		return errors.New("password tidak boleh hanya berisi spasi")
	}
	if r.Name, err = cleanText("name", r.Name, 50); err != nil {
		return err
	}
	return nil
}

// dari table customers. kecuali email dari table users
type UserRegisterResponse struct {
	ID               uint   `json:"id"`
	Name             string `json:"name"`
	Email            string `json:"email"`
	Phone            string `json:"phone"`
	Address          string `json:"address"`
	Deposit          int    `json:"deposit"`
	MembershipStatus string `gorm:"default:active" json:"membership_status"`
}

type AuthInputLogin struct {
	Email    string `json:"email" binding:"required,email" example:"cepy@mail.com"`
	Password string `json:"password" binding:"required" example:"password123"`
}

// Validate lowercase email
func (r *AuthInputLogin) Validate() error {
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	return nil
}

type LoginResponse struct {
	Message string `json:"message"`
	Token   string `json:"token"`
	Data    struct {
		Email string `json:"email"`
	} `json:"data"`
}

type DepositTransactionsRequest struct {
	Amount int `json:"amount"`
}

func (r *DepositTransactionsRequest) Validate() error {
	if r.Amount <= 0 {
		return errors.New("amount wajib diisi dan harus lebih dari 0")
	}
	return nil
}
