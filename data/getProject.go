package data

import (
	"errors"
	"fmt"
	"path/filepath"
)

func GetProject(dirPath, entryName string) (entryPath string, err error) {
	entryPath = filepath.Join(dirPath, entryName)
	if ProjectExists(entryPath) {
		return entryPath, nil
	}
	errMsg := fmt.Sprintf("project %s does not exist", entryName)
	return "", errors.New(errMsg)
}
