package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/aleksey925/recall/internal/auth"
)

func genHash(value string, in io.Reader, prompt io.Writer) (string, error) {
	password := value
	if value == "" || value == "-" {
		_, _ = fmt.Fprint(prompt, "Password: ")
		line, err := bufio.NewReader(in).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", fmt.Errorf("read the password from stdin: %w", err)
		}
		password = strings.TrimRight(line, "\r\n")
		if password == "" {
			return "", errors.New("no password given, type it after Password: and press Enter")
		}
	} else {
		log.Printf("[WARN] the password was passed on the command line, where ps and the shell history keep it, " +
			"run recall hash with no argument and type it instead")
	}
	return auth.HashPassword(password)
}
