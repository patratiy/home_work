package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"time"
)

func main() {
	timeout := flag.Duration("timeout", 10*time.Second, "TCP connection timeout")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [--timeout=10s] host port\n", os.Args[0])
	}
	flag.Parse()
	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(2)
	}

	address := net.JoinHostPort(flag.Arg(0), flag.Arg(1))
	client := NewTelnetClient(address, *timeout, os.Stdin, os.Stdout)
	if err := run(client, address); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(client TelnetClient, address string) error {
	if err := client.Connect(); err != nil {
		return err
	}
	defer client.Close()
	fmt.Fprintln(os.Stderr, "...Connected to", address)

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	defer signal.Stop(interrupt)

	sent := make(chan error, 1)
	received := make(chan error, 1)
	go func() { sent <- client.Send() }()
	go func() { received <- client.Receive() }()

	for {
		select {
		case err := <-sent:
			if err != nil {
				return err
			}
			fmt.Fprintln(os.Stderr, "...EOF")
		case err := <-received:
			if err != nil {
				return err
			}
			fmt.Fprintln(os.Stderr, "...Connection was closed by peer")
			return nil
		case <-interrupt:
			fmt.Fprintln(os.Stderr, "...Interrupted")
			return nil
		}
	}
}
