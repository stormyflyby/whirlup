package data

import (
	"fmt"
	"log"
	"os"
)

func Read(dataPath string) string {
	fmt.Println(dataPath)
	data, err := os.ReadFile(dataPath)
	if err != nil {
		log.Fatalln(err.Error())
	}
	return string(data)
}
