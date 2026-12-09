package data

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.io/stormyflyby/whirlup/constants"
)

func CreateEntry(dirPath, entryName string) (entryPath string, err error) {
	entryPath = filepath.Join(dirPath, entryName)
	pathContent := "path_string\n"
	timeContent := "0h0m0s\n"

	// check if path already exists
	_, err = os.Stat(entryPath)
	if !errors.Is(err, os.ErrNotExist) {
		return entryPath, nil
	}

	mkEntryErr := os.MkdirAll(entryPath, 0755)
	if mkEntryErr != nil {
		mkEntryErrMsg := fmt.Sprintf("error creating entry: %s", mkEntryErr.Error())
		return "", errors.New(mkEntryErrMsg)
	}

	CreateFile(entryPath, constants.PathFile, pathContent)
	CreateFile(entryPath, constants.TimeFile, timeContent)

	return entryPath, nil
}
