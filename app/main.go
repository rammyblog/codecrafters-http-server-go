package main

import (
	"fmt"
	"net"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	fmt.Println("Logs from your program will appear here!")

	// TODO: Uncomment the code below to pass the first stage

	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}
	tmp := make([]byte, 1024)
	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting: ", err.Error())
			continue
		}

		n, err := conn.Read(tmp)
		if err != nil {
			conn.Close()
			continue
		}

		requestData := string(tmp[:n])

		// Split request into headers and body
		parts := strings.Split(requestData, "\r\n\r\n")
		if len(parts) < 1 {
			conn.Close()
			continue
		}

		headersSection := parts[0]
		body := ""
		if len(parts) > 1 {
			body = parts[1]
		}

		// Split headers into lines
		headerLines := strings.Split(headersSection, "\r\n")
		if len(headerLines) == 0 {
			conn.Close()
			continue
		}

		// Parse request line (first line)
		requestLine := headerLines[0]
		requestParts := strings.Split(requestLine, " ")
		if len(requestParts) < 3 {
			conn.Close()
			continue
		}

		method := requestParts[0]
		path := requestParts[1]
		version := requestParts[2]

		// Parse headers (skip first line which is request line)
		headers := make(map[string]string)
		for i := 1; i < len(headerLines); i++ {
			line := headerLines[i]
			if strings.TrimSpace(line) == "" {
				continue
			}
			before, after, ok := strings.Cut(line, ":")
			if ok {
				key := strings.TrimSpace(before)
				value := strings.TrimSpace(after)
				headers[key] = value
			}
		}

		// fmt.Printf("Method: %s, Path: %s, Version: %s\n", method, path, version)
		// fmt.Printf("Headers: %+v\n", headers)
		// fmt.Printf("Body: %s\n", body)

		// Handle different routes
		if after, ok :=strings.CutPrefix(path, "/echo/"); ok  {
			subpath := after
			response := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", len(subpath), subpath)
			conn.Write([]byte(response))
		} else if path == "/user-agent" {
			userAgent := headers["User-Agent"]
			if userAgent == "" {
				userAgent = "Unknown"
			}
			response := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", len(userAgent), userAgent)
			conn.Write([]byte(response))
		} else if path != "/" {
			conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
		} else {
			conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
		}

		conn.Close()
	}

}
