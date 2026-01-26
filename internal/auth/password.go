package auth

import "github.com/alexedwards/argon2id"

func HashPassword(input string) (string, error) {
	params := &argon2id.DefaultParams
	hash, err := argon2id.CreateHash(input, *params)
	if err != nil {
		return "", err
	}
	return hash, nil
}

func CheckPassword(password, hash string) (bool, error) {
	samePass, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, err
	}
	return samePass, nil
}
