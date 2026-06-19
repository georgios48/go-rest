package user

import (
	"errors"
	"net/mail"
	"strings"

	"github.com/georgios48/go-rest/models"
)

type User struct {
	models.BaseModel // Inherit BaseModel properties

	Email     string
	FirstName string
	LastName  string
}

func (u *User) NormalizeEmail() {
	u.Email = strings.TrimSpace(strings.ToLower(u.Email))
}

// Validators

// Main Validator
func (u *User) Validate() error {
	if err := u.ValidateEmail(); err != nil {
		return err
	}

	if err := u.ValidateName(); err != nil {
		return err
	}

	return nil
}

// Each field validators
func (u *User) ValidateEmail() error {
	// Validate if email contains
	if strings.TrimSpace(u.Email) == "" {
		return errors.New("Email is required")
	}

	if _, err := mail.ParseAddress(u.Email); err != nil {
		return errors.New("email address incorrect format")
	}

	return nil
}

func (u *User) ValidateName() error {
	if strings.TrimSpace(u.FirstName) == "" {
		return errors.New("first name cannot be empty")
	}

	if strings.TrimSpace(u.LastName) == "" {
		return errors.New("last name cannot be empty")
	}

	return nil
}
