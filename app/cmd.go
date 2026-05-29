package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type Command struct {
	Type           CommandType
	Cmd            string
	Args           []string
	ExecutablePath string
}

type CommandType int

const (
	echo CommandType = iota
	type_
	exit
	executable
	unknown
)

func (c Command) Execute(shell *Shell) (err error) {
	switch c.Type {
	case echo:
		_, err = fmt.Println(strings.Join(c.Args, " "))
	case type_:
		cmd, er := shell.ParseCommand(c.Args[0])
		if er != nil {
			return er
		}
		_, err = fmt.Println(cmd)
	case exit:
		exitCode := 0
		if len(c.Args) > 0 {
			code, err := strconv.Atoi(c.Args[0])
			if err != nil {
				return err
			}
			exitCode = code
		}
		os.Exit(exitCode)
	case executable:
		_, file := filepath.Split(c.ExecutablePath)
		cmd := exec.Command(file, c.Args...)
		cmd.Dir = shell.Cwd
		cmd.Path = c.ExecutablePath
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		err = cmd.Run()
	case unknown:
		return errors.New(c.Cmd + ": not found")
	}

	return
}

func (c Command) String() string {
	switch c.Type {
	case unknown:
		return fmt.Sprintf("%s: not found", c.Cmd)
	case executable:
		return fmt.Sprintf("%s is %s", c.Cmd, c.ExecutablePath)
	default:
		return fmt.Sprintf("%s is a shell builtin", c.Cmd)
	}
}
