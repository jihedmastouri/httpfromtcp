package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	udpAddr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		panic(fmt.Sprintf("failed to resolve udp, %v", err))
	}

	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		panic(fmt.Sprintf("failed to dial udp, %v", err))
	}
	defer conn.Close()

	br := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		str, err := br.ReadString('\n')
		if err != nil {
			panic(fmt.Sprintf("failed to read from stdin, %v", err))
		}

		_, err = conn.Write([]byte(str))
		if err != nil {
			log.Println(err)
		}
	}

}
