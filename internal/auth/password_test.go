package auth

import "testing"

func TestHashPassword(t *testing.T) {
	password := "mysecretpassword"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	if hash == "" {
		t.Fatal("Hash should not be empty")
	}

	if hash == password {
		t.Fatal("Hash should not equal plain password")
	}
}

func TestVerifyPassword(t *testing.T) {
	password := "mysecretpassword"
	wrongPassword := "wrongpassword"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	// Test correct password
	if !VerifyPassword(password, hash) {
		t.Fatal("Should verify correct password")
	}

	// Test wrong password
	if VerifyPassword(wrongPassword, hash) {
		t.Fatal("Should not verify wrong password")
	}
}
