package data

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.io/stormyflyby/whirlup/constants"
)

func CreateProject(dirPath, entryName string) (entryPath string, err error) {
	entryPath = filepath.Join(dirPath, entryName)

	pathContent, wdErr := os.Getwd()
	if wdErr != nil {
		return "", wdErr
	}

	timeContent := "0h0m0s\n"

	if ProjectExists(entryPath) {
		entryExistsErrMsg := fmt.Sprintf("project %s already exists", entryName)
		return "", errors.New(entryExistsErrMsg)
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
