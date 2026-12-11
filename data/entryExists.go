package data

import (
	"errors"
	"os"
)

func EntryExists(entryPath string) bool {
	_, err := os.Stat(entryPath)
	return !errors.Is(err, os.ErrNotExist)
}
