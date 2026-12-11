package data

import (
	"errors"
	"fmt"
	"path/filepath"
)

func GetEntry(dirPath, entryName string) (entryPath string, err error) {
	entryPath = filepath.Join(dirPath, entryName)
	if EntryExists(entryPath) {
		return entryPath, nil
	}
	errMsg := fmt.Sprintf("entry %s does not exist", entryName)
	return "", errors.New(errMsg)
}
