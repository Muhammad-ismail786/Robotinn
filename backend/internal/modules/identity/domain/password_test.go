package domain

import "testing"

func TestPasswordHashAndVerify(t *testing.T) {
	password := "RobotinnTest123!"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if !VerifyPassword(password, hash) {
		t.Fatal("password verification failed")
	}

	if VerifyPassword("WrongPassword123!", hash) {
		t.Fatal("wrong password was accepted")
	}
}
