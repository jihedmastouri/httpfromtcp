package main

import (
	"fmt"
	"io"
	"net"
	"strings"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	ch := make(chan string)
	go func(io.ReadCloser, chan<- string) {
		defer close(ch)
		defer f.Close()

		currentLine := ""
		for {
			buf := make([]byte, 8)
			n, err := f.Read(buf)
			if err != nil {
				if err != io.EOF {
					panic(fmt.Sprintf("failed to read from file. err: %v", err))
				}
				break
			}

			currentLine += string(buf[:n])
			parts := strings.Split(currentLine, "\n")
			l := len(parts)
			if l > 0 {
				for _, p := range parts[:l-1] {
					ch <- p
				}
				currentLine = parts[l-1]
			}
		}

		if len(currentLine) > 0 {
			ch <- currentLine
		}

	}(f, ch)
	return ch
}

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		panic(fmt.Sprintf("failed to start listening. err: %v", err))
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			panic(fmt.Sprintf("failed to open connection. err: %v", err))
		}

		ch := getLinesChannel(conn)
		for v := range ch {
			fmt.Printf("read: %s\n", v)
		}
	}

}
