package hw10programoptimization

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	jsoniter "github.com/json-iterator/go"
)

type User struct {
	ID       int
	Name     string
	Username string
	Email    string
	Phone    string
	Password string
	Address  string
}

type DomainStat map[string]int

func GetDomainStat(r io.Reader, domain string) (DomainStat, error) {
	result := make(DomainStat)
	reader := bufio.NewReader(r)
	var user struct{ Email string }
	for {
		line, err := reader.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			// ReadSlice reuses its buffer, so keep the prefix of a long record.
			prefix := append([]byte(nil), line...)
			line, err = reader.ReadBytes('\n')
			line = append(prefix, line...)
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("read user: %w", err)
		}
		if len(line) == 0 {
			return result, nil
		}

		user.Email = ""
		if err := jsoniter.ConfigCompatibleWithStandardLibrary.Unmarshal(line, &user); err != nil {
			return nil, fmt.Errorf("decode user: %w", err)
		}

		_, host, ok := strings.Cut(user.Email, "@")
		dot := strings.LastIndexByte(host, '.')
		if ok && dot > 0 && strings.EqualFold(host[dot+1:], domain) {
			result[strings.ToLower(host)]++
		}
	}
}
