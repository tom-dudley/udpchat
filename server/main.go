package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	packetConn, err := net.ListenUDP("udp", &net.UDPAddr{
		IP:   []byte{127, 0, 0, 1},
		Port: 12345,
	})
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	users := map[string]net.Addr{}

	fmt.Println("Started chat server")

	for {
		p := make([]byte, 1024)
		n, addr, err := packetConn.ReadFrom(p)
		if err != nil {
			fmt.Println(err.Error())
			os.Exit(1)
		}

		if string(p[:10]) == "<username>" {
			username := string(p[10:n])
			_, ok := users[username]
			if ok {
				fmt.Printf("Another user attempted to join with username %s\n", username)
				continue
			}
			fmt.Printf("User joined: %s\n", username)
			users[username] = addr
			continue
		}

		message := string(p[:n])
		fmt.Printf("Got message from %s: %s\n", addr, message)
		for user, address := range users {
			fmt.Printf("Comparing %s and %s\n", address, addr)
			if address.String() == addr.String() {
				message = fmt.Sprintf("(%s) %s", user, message)
			}
		}

		for user, address := range users {
			if address.String() == addr.String() {
				continue
			}

			fmt.Printf("Relaying message to %s\n", user)

			n, err = packetConn.WriteTo([]byte(message), address)
			if err != nil {
				fmt.Println(err.Error())
				os.Exit(1)
			}
		}

	}
}
