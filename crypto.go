package main

import (
	"log"

	"golang.org/x/crypto/bcrypt"
)

// hashes passwords up to 72 bytes long. If longer, it'll be trimmed.
func HashPassword(input []byte) []byte {
	if len(input) > 72 {
		input = input[:72]
	}

	hash, err := bcrypt.GenerateFromPassword(input, 12)
	if err != nil {
		log.Fatal("Couldn't hash the password: " + err.Error())
	}

	return hash
}

func ValidatePassword(hash []byte, password []byte) bool {
	return bcrypt.CompareHashAndPassword(hash, password) == nil
}
