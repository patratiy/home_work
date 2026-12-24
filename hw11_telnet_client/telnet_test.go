package main

import (
	"bytes"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTelnetClient(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		l, err := net.Listen("tcp", "127.0.0.1:")
		require.NoError(t, err)
		defer func() { require.NoError(t, l.Close()) }()

		var wg sync.WaitGroup
		wg.Add(2)

		go func() {
			defer wg.Done()

			in := &bytes.Buffer{}
			out := &bytes.Buffer{}

			timeout, err := time.ParseDuration("10s")
			require.NoError(t, err)

			client := NewTelnetClient(l.Addr().String(), timeout, io.NopCloser(in), out)
			require.NoError(t, client.Connect())
			defer func() { require.NoError(t, client.Close()) }()

			in.WriteString("hello\n")
			err = client.Send()
			require.NoError(t, err)

			err = client.Receive()
			require.NoError(t, err)
			require.Equal(t, "world\n", out.String())
		}()

		go func() {
			defer wg.Done()

			conn, err := l.Accept()
			require.NoError(t, err)
			require.NotNil(t, conn)
			defer func() { require.NoError(t, conn.Close()) }()

			request := make([]byte, 1024)
			n, err := conn.Read(request)
			require.NoError(t, err)
			require.Equal(t, "hello\n", string(request)[:n])

			n, err = conn.Write([]byte("world\n"))
			require.NoError(t, err)
			require.NotEqual(t, 0, n)
		}()

		wg.Wait()
	})
}

func TestRunUnavailableServer(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	address := listener.Addr().String()
	require.NoError(t, listener.Close())

	client := NewTelnetClient(address, 250*time.Millisecond, io.NopCloser(bytes.NewReader(nil)), io.Discard)
	err = run(client, address)
	var opErr *net.OpError
	require.ErrorAs(t, err, &opErr)
	require.Equal(t, "dial", opErr.Op)
}

func TestRunShutdown(t *testing.T) {
	for _, tc := range []struct {
		name     string
		closeEOF bool
	}{
		{name: "stdin EOF", closeEOF: true},
		{name: "peer closes while stdin is open"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
			require.NoError(t, err)
			defer listener.Close()
			deadline := time.Now().Add(5 * time.Second)
			require.NoError(t, listener.SetDeadline(deadline))

			input, writer := io.Pipe()
			defer writer.Close()
			var output bytes.Buffer
			address := listener.Addr().String()
			client := NewTelnetClient(address, time.Second, input, &output)
			done := make(chan error, 1)
			go func() { done <- run(client, address) }()

			conn, err := listener.Accept()
			require.NoError(t, err)
			defer conn.Close()
			require.NoError(t, conn.SetDeadline(deadline))
			if tc.closeEOF {
				require.NoError(t, writer.Close())
				_, err = conn.Read(make([]byte, 1))
				require.ErrorIs(t, err, io.EOF)
			} else {
				_, err = io.WriteString(conn, "last message")
				require.NoError(t, err)
				require.NoError(t, conn.Close())
			}

			select {
			case err := <-done:
				require.NoError(t, err)
			case <-time.After(time.Until(deadline)):
				t.Fatal("client did not exit")
			}
			if !tc.closeEOF {
				require.Equal(t, "last message", output.String())
			}
		})
	}
}
