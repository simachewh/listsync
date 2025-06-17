package spotifyclient

import (
	"encoding/json"
	"os"

	"golang.org/x/oauth2"
)

func SaveTokenToFile(path string, token *oauth2.Token) (bool, error) {
	data, err := json.Marshal(token)
	if err != nil {
		return false, err
	}
	err = os.WriteFile(path, data, 0600)
	if err != nil {
		return false, err
	}
	return true, nil
}

func LoadTokenFromFile(path string) (*oauth2.Token, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var token oauth2.Token
	err = json.Unmarshal(data, &token)
	if err != nil {
		return nil, err
	}
	return &token, nil
}
