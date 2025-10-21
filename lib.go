package go_static_lib

import (
	"os"
)

func WriteStringToFile(filePath string, content string) error {
	return os.WriteFile(filePath, []byte(content), 0644)
}

func ReadStringFromFile(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {

		return "", err
	}
	return string(data), nil
}
