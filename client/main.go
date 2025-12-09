package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	username := os.Args[1]

	conn, err := net.Dial("udp", "127.0.0.1:12345")
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	_, err = fmt.Fprint(conn, "<username>"+username)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	// Receiving messages
	go func() {
		for {
			b := make([]byte, 1024)
			n, err := conn.Read(b)
			if err != nil {
				fmt.Println(err.Error())
				os.Exit(1)
			}

			// Insert a line (move up one line and create new line)
			fmt.Printf("\033[1A")
			fmt.Printf("\n")
			// Delete placeholder '> '
			fmt.Printf("\r\033[K")
			// Print message
			fmt.Println(string(b[:n]))
			// Move down a line and put back placeholder
			fmt.Printf("\033[1B")
			fmt.Printf("> ")
		}
	}()

	reader := bufio.NewReader(os.Stdin)
	// Sending messages
	for {
		fmt.Printf("> ")
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println(err.Error())
			os.Exit(1)
		}

		message = strings.TrimSpace(message)

		_, err = fmt.Fprint(conn, message)
		if err != nil {
			fmt.Println(err.Error())
			os.Exit(1)
		}
	}
}
