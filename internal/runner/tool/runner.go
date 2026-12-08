// Package tool 은 운영 도구의 명령을 조립한다.
package tool

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/gtcheols/rcnd-common/apps"
	"golang.org/x/term"

	"github.com/gtcheols/rcnd-zzul/internal/service/auth"
)

// Options 는 zzul-tool 의 실행 옵션이다.
func Options() []apps.AppOption {
	return []apps.AppOption{
		apps.WithConfigRequired(false),
		apps.WithCommand("hash-password", "관리자 비밀번호의 해시를 만든다 (비밀번호는 표준 입력)", hashPassword),
	}
}

func hashPassword(context.Context) error {
	password, err := readPassword(os.Stdin, os.Stderr)
	if err != nil {
		return err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	fmt.Println(hash)
	return nil
}

// readPassword 는 터미널이면 화면에 보이지 않게 두 번 받고, 아니면 한 줄을 읽는다.
// 비밀번호를 인자로 받지 않는다. (명령 기록과 프로세스 목록에 남음)
func readPassword(in *os.File, prompt io.Writer) (string, error) {
	fd := int(in.Fd())
	if !term.IsTerminal(fd) {
		line, err := bufio.NewReader(in).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	read := func(label string) (string, error) {
		fmt.Fprint(prompt, label)
		b, err := term.ReadPassword(fd)
		fmt.Fprintln(prompt)
		return string(b), err
	}
	first, err := read("Password: ")
	if err != nil {
		return "", err
	}
	second, err := read("Again: ")
	if err != nil {
		return "", err
	}
	if first != second {
		return "", errors.New("passwords do not match")
	}
	return first, nil
}
