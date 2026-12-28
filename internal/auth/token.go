package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type TokenData struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func tokenPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".askreditor_token.json"), nil
}

func SaveToken(result LoginResponse) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	path, err := tokenPath()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func loadToken() (TokenData, error) {
	path, err := tokenPath()
	if err != nil {
		return TokenData{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return TokenData{}, fmt.Errorf("not logged in, please run `askreditor login <email> <password>`")
	}
	var token TokenData
	if err := json.Unmarshal(data, &token); err != nil {
		return TokenData{}, fmt.Errorf("invalid token file, try logging in again")
	}
	return token, nil
}

func GetToken() (string, error) {
	token, err := loadToken()
	if err != nil {
		return "", err
	}
	return token.AccessToken, nil
}
