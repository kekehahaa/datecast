
package crypt

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func HashString(str string, cost int) ([]byte, error) {
	const op = "crypt.HashString"

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(str), cost)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return hashedPassword, nil
}

func CompareHashString(hashedStr1, str2 string) error {
	const op = "crypt.CompareHashString"

	err := bcrypt.CompareHashAndPassword([]byte(hashedStr1), []byte(str2))
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
