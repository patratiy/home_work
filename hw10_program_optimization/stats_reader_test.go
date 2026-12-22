//go:build !bench

package hw10programoptimization

import (
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/require"
)

func TestGetDomainStatEmptyInput(t *testing.T) {
	stat, err := GetDomainStat(strings.NewReader(""), "com")
	require.NoError(t, err)
	require.Equal(t, DomainStat{}, stat)
}

func TestGetDomainStatShortReads(t *testing.T) {
	data := `{"Email":"first@Example.com"}` + "\r\n" + `{"Email":"second@EXAMPLE.Com"}`
	reader := iotest.OneByteReader(strings.NewReader(data))

	stat, err := GetDomainStat(reader, "COM")
	require.NoError(t, err)
	require.Equal(t, DomainStat{"example.com": 2}, stat)
}

func TestGetDomainStatLongRecords(t *testing.T) {
	name := strings.Repeat("x", 70_000)
	data := `{"Email":"first@one.org","Name":"` + name + `"}
{"Email":"second@two.org"}
{"Name":"` + name + `","Email":"third@three.org"}`

	stat, err := GetDomainStat(strings.NewReader(data), "org")
	require.NoError(t, err)
	require.Equal(t, DomainStat{"one.org": 1, "two.org": 1, "three.org": 1}, stat)
}

func TestGetDomainStatReadError(t *testing.T) {
	reader := io.MultiReader(
		strings.NewReader(`{"Email":"first@example.com"}
{"Email":`),
		iotest.ErrReader(io.ErrUnexpectedEOF),
	)

	stat, err := GetDomainStat(reader, "com")
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	require.Nil(t, stat)
}

func TestGetDomainStatMissingAddressParts(t *testing.T) {
	data := `{"Email":"first@example.com"}
{"Email":null}
{"Email":""}
{"Email":"example.com"}
{"Email":"second@localhost"}
{"Email":"third@.com"}`

	stat, err := GetDomainStat(strings.NewReader(data), "com")
	require.NoError(t, err)
	require.Equal(t, DomainStat{"example.com": 1}, stat)
}
