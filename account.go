package main

import (
	"golang.org/x/crypto/bcrypt"
)

// Account struct
type Account struct {
	Username string `json:"username,omitempty"`
	Password string `json:"-"`
}

func RegisterAccount(account *Account) *Account {
	account.Password = HashPassword(account.Password)
	return account
}

func HashPassword(password string) string {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return ""
	}
	return string(hashedPassword)
}

func VerifyPassword(password string, hashedPassword string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)) == nil
}


