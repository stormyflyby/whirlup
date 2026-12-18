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
	cwd, wdErr := os.Getwd()
	if wdErr != nil {
		log.Fatalln(wdErr.Error())
	}
	log.Println(cwd)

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
		entryPath, err = data.CreateProject(dirPath, projectName)
		if err != nil {
			log.Fatalln(err.Error())
		}
	} else {
		entryPath, err = data.GetProject(dirPath, projectName)
		if err != nil {
			log.Fatalln(err.Error())
		}
	}

	// open editor
	pathFilePath := filepath.Join(entryPath, constants.PathFile)
	projectPath := data.Read(pathFilePath)
	cmd := exec.Command(constants.EditorCommand, projectPath)
	if cmdErr := cmd.Run(); cmdErr != nil {
		log.Fatalln(cmdErr.Error())
	}

	timeFilePath := filepath.Join(entryPath, constants.TimeFile)
	timeString := data.Read(timeFilePath)

	fmt.Println(timeString)

	timeTicker := time.NewTicker(time.Second)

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
