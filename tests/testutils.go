package tests

import "testing"

func CheckFailure(err error, t *testing.T) {
	if err != nil {
		t.Fatalf("expecting nil error, got: %s", err)
	}
}

func ConfigrmFailure(err error, t *testing.T, expectedMessage string) {
	if err == nil {
		t.Fatalf("expecting error '%s', got nil instead", expectedMessage)
	}
}
