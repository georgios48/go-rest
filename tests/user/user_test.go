package user_test

import (
	"testing"

	"github.com/georgios48/go-rest/models/user"
	"github.com/georgios48/go-rest/tests"
)

func TestHappyPath(t *testing.T) {
	u := user.User{
		Email:     "testMail@gmail.com",
		FirstName: "John",
		LastName:  "Doe",
	}

	u.NormalizeEmail()

	err := u.Validate()

	tests.CheckFailure(err, t)
}

func TestInvalidFirstName(t *testing.T) {
	u := user.User{
		Email:     "testMail@gmail.com",
		FirstName: "     ",
		LastName:  "Doe",
	}

	u.NormalizeEmail()

	err := u.Validate()

	expectedMessage := "first name cannot be empty"
	tests.ConfigrmFailure(err, t, expectedMessage)
}

func TestInvalidLastName(t *testing.T) {
	u := user.User{
		Email:     "testMail@gmail.com",
		FirstName: "John",
		LastName:  "   ",
	}

	u.NormalizeEmail()

	err := u.Validate()

	expectedMessage := "last name cannot be empty"
	tests.ConfigrmFailure(err, t, expectedMessage)
}

func TestEmptyEmail(t *testing.T) {
	u := user.User{
		Email:     "   ",
		FirstName: "John",
		LastName:  "Doe",
	}

	u.NormalizeEmail()

	err := u.Validate()

	expectedMessage := "last name cannot be empty"
	tests.ConfigrmFailure(err, t, expectedMessage)
}
