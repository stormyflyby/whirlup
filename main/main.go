package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.io/stormyflyby/whirlup/constants"
	"github.io/stormyflyby/whirlup/data"
	"github.io/stormyflyby/whirlup/timetracker"
)

func main() {
	baseCommand := "go run main/main.go"
	args := os.Args[1:]
	if len(args) < 2 {
		errMsg := fmt.Sprintf("usage:\n%s create <projectName>\n%s start <projectName>", baseCommand, baseCommand)
		log.Fatalln(errMsg)
	}
	command := args[0]
	projectName := args[1]

	dirPath := data.Init()

	var entryPath string
	var err error
	if command == "create" {
		entryPath, err = data.CreateEntry(dirPath, projectName)
		if err != nil {
			fmt.Println(err.Error())
		}
	} else {
		entryPath, err = data.GetEntry(dirPath, projectName)
		if err != nil {
			fmt.Println(err.Error())
		}
	}

	fmt.Println(data.Read(filepath.Join(entryPath, constants.TimeFile)))

	timeTicker := time.NewTicker(time.Second)
	timeFilePath := filepath.Join(entryPath, "time.txt")
	timeData, err := os.ReadFile(timeFilePath)
	if err != nil {
		log.Fatalln(err)
	}

	timeString := string(timeData)
	var timeErr error
	go func() {
		for _ = range timeTicker.C {
			timeString, timeErr = timetracker.Increment(timeString)
			if timeErr != nil {
				log.Fatalln(timeErr)
			}
			err = os.WriteFile(timeFilePath, []byte(timeString), 0755)
			if err != nil {
				log.Fatalln(err)
			}

			cmd := exec.Command("clear")
			cmd.Stdout = os.Stdout
			err = cmd.Run()
			if err != nil {
				log.Fatalln(err)
			}
			fmt.Println(timeString)
		}
	}()

	defer func() {
		fmt.Println("closing thread")
	}()

	fmt.Scanln()
}
