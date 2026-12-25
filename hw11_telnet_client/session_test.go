package main

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRunUnavailableServer(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	address := listener.Addr().String()
	require.NoError(t, listener.Close())

	client := NewTelnetClient(address, 250*time.Millisecond, io.NopCloser(bytes.NewReader(nil)), io.Discard)
	require.NoError(t, client.Close())
	err = run(client, address)
	var opErr *net.OpError
	require.ErrorAs(t, err, &opErr)
	require.Equal(t, "dial", opErr.Op)
	require.NoError(t, client.Close())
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
				select {
				case err := <-done:
					t.Fatalf("client exited before the server replied: %v", err)
				case <-time.After(time.Second):
				}
			}
			_, err = io.WriteString(conn, "last message")
			require.NoError(t, err)
			require.NoError(t, conn.Close())

			select {
			case err := <-done:
				require.NoError(t, err)
			case <-time.After(time.Until(deadline)):
				t.Fatal("client did not exit")
			}
			require.Equal(t, "last message", output.String())
		})
	}
}
