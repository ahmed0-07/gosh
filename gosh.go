package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func handleCd(args []string) {
	if len(args) != 1 {
		fmt.Println("cd: expected exactly 1 argument")
		return
	}

	err := os.Chdir(args[0])
	if err != nil {
		fmt.Println("error: ", err)
	}
}

func execute(command string) bool {
	parts := strings.Fields(command)

	if len(parts) == 0 {
		return false
	}

	program := parts[0]
	args := parts[1:]

	if program == "cd" {
		handleCd(args)
		return false
	}

	if program == "exit" {
		return true
	}

	exe := exec.Command(program, args...)
	exe.Stdout = os.Stdout
	exe.Stderr = os.Stderr
	err := exe.Run()

	if err != nil {
		fmt.Println("error: ", err)
	}

	return false
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		path, err := os.Getwd()
		if err != nil {
			fmt.Println("error: ", err)
			break
		}

		fmt.Println(path)
		fmt.Print("gosh> ")

		command, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("error: ", err)
			continue
		}

		isExit := execute(command)
		if isExit {
			break
		}
	}
}
