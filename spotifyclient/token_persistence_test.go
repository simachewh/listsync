package spotifyclient

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"golang.org/x/oauth2"

	"listsync/testfixtures"
)

func TestSaveTokenToFile_CreatesCorrectJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token.json")
	expected, err := testfixtures.ValidToken()

	if err != nil {
		t.Fatal("Can't find Token to save", err)
	}
	_, saveErr := SaveTokenToFile(path, expected)
	if saveErr != nil {
		t.Fatal("Can't save the token", saveErr)
	}
	got, readErr := readTokenHelper(path)
	if readErr != nil {
		t.Fatal("Can't read token", err)
	}

	if reflect.DeepEqual(expected, got) == false {
		t.Fatalf("Expected: %v, got: %v", expected, got)
	}

}

func TestReadTokenFromFile_ReadsCorrectToken(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token.json")
	expected, err := testfixtures.ValidToken()
	if err != nil {
		t.Fatal("Can't find Token to save", err)
	}
	data, marshalErr := json.Marshal(expected)
	if marshalErr != nil {
		t.Fatal("Can't marshal Token to save", marshalErr)
	}
	saveErr := os.WriteFile(path, data, 0600)
	if saveErr != nil {
		t.Fatal("Can't save the token to file", saveErr)
	}

	token, loadErr := LoadTokenFromFile(path)
	if loadErr != nil {
		t.Fatal("Can't read token from file", loadErr)
	}

	if reflect.DeepEqual(expected, token) == false {
		t.Fatalf("Expected: %v, got: %v", expected, token)
	}
}

func readTokenHelper(path string) (*oauth2.Token, error) {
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
