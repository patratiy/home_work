package hw10programoptimization

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetDomainStatEmailFields(t *testing.T) {
	data := `{"Email":"first@Mail.Example.COM"}
{"Name":"missing email"}
{"Email":"second\u0040mail.example.com"}
{"Email":"third@example.com.ua"}
{"Email":"fourth.com@example.org"}
`
	stat, err := GetDomainStat(strings.NewReader(data), "com")
	require.NoError(t, err)
	require.Equal(t, DomainStat{"mail.example.com": 2}, stat)
}

func TestGetDomainStatIncompleteRecord(t *testing.T) {
	data := `{"Email":"first@example.com"}
{"Email":`
	stat, err := GetDomainStat(strings.NewReader(data), "com")
	require.Error(t, err)
	require.Nil(t, stat)
}
