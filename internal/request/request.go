package request

import (
	"fmt"
	"io"
	"strings"
)

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type Request struct {
	RequestLine RequestLine
	// Headers     map[string]string
	// Body        []byte
}

// GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n

func getLinesChannel(r io.Reader) <-chan string {
	ch := make(chan string)
	go func(io.Reader, chan<- string) {
		defer close(ch)

		currentLine := ""
		for {
			buf := make([]byte, 8)
			n, err := r.Read(buf)
			if err != nil {
				if err != io.EOF {
					panic(fmt.Sprintf("failed to read from file. err: %v", err))
				}
				break
			}

			currentLine += string(buf[:n])
			parts := strings.Split(currentLine, "\r\n")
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

	}(r, ch)
	return ch
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	req := &Request{
		RequestLine: RequestLine{},
	}
	idx := 0
	ch := getLinesChannel(reader)
	for line := range ch {
		switch idx {
		case 0:
			sections := strings.Split(strings.Trim(line, " \t\r\n"), " ")
			if len(sections) != 3 {
				return nil, fmt.Errorf("Invalid number of parts in request line")
			}
			req.RequestLine.Method = sections[0]
			req.RequestLine.RequestTarget = sections[1]
			req.RequestLine.HttpVersion = strings.TrimPrefix(strings.ToLower(sections[2]), "http/")
		}
		idx++
	}

	return req, nil
}
