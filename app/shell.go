package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Shell struct {
	Path []string
}

func NewShell() Shell {
	path := os.Getenv("PATH")
	return Shell{
		Path: strings.Split(path, string(os.PathListSeparator)),
	}
}

func (shell *Shell) Exec() error {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("$ ")
		input, err := reader.ReadString('\n')
		if err != nil {
			return err
		}

		input = strings.Trim(input, "\r\n ")

		cmd, err := shell.ParseCommand(input)
		if err != nil {
			fmt.Println(err.Error())
			continue
		}
		err = cmd.Execute(shell)
		if err != nil {
			fmt.Println(err.Error())
		}
	}
}

func (shell *Shell) ParseCommand(cmd string) (Command, error) {
	argv := strings.Split(cmd, " ")
	command := Command{
		Type: unknown,
		Cmd:  argv[0],
		Args: argv[1:],
	}

	switch argv[0] {
	case "echo":
		command.Type = echo
	case "type":
		command.Type = type_
	case "pwd":
		command.Type = pwd
	case "cd":
		command.Type = cd
	case "exit":
		command.Type = exit
	default:
		if path, err := shell.FindExecutable(argv[0]); err == nil {
			command.Type = executable
			command.ExecutablePath = path
		} else {
			return command, errors.New(argv[0] + ": not found")
		}
	}

	return command, nil
}

func (shell *Shell) FindExecutable(path string) (string, error) {
	if path[0] == '.' {
		stat, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		if stat.Mode()&0111 == 0 {
			return "", errors.New("file is not executable")
		}
		return path, nil
	}

	for _, dir := range shell.Path {
		fullPath := filepath.Join(dir, path)
		stat, err := os.Stat(fullPath)
		if err != nil || stat.Mode()&0111 == 0 {
			continue
		}
		return fullPath, nil
	}

	return "", errors.New("file not found")
}
