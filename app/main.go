package main

import (
	"bufio"
	"fmt"
	"log"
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
	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting: ", err.Error())
			return
		}
		go handleReq(conn)
	}

}

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func handleReq(conn net.Conn) {
	tmp := make([]byte, 1024)
	n, err := conn.Read(tmp)
	if err != nil {
		conn.Close()
		return

	}

	requestData := string(tmp[:n])

	// Split request into headers and body
	parts := strings.Split(requestData, "\r\n\r\n")
	if len(parts) < 1 {
		conn.Close()
		return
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
		return
	}

	// Parse request line (first line)
	requestLine := headerLines[0]
	requestParts := strings.Split(requestLine, " ")
	if len(requestParts) < 3 {
		conn.Close()
		return
	}

	method := requestParts[0]
	path := requestParts[1]
	version := requestParts[2]

	// Parse headers (skip first line which is request line)
	headers := make(map[string]string)
	for i := 1; i < len(headerLines); i++ {
		line := headerLines[i]
		if strings.TrimSpace(line) == "" {
			return
		}
		before, after, ok := strings.Cut(line, ":")
		if ok {
			key := strings.TrimSpace(before)
			value := strings.TrimSpace(after)
			headers[key] = value
		}
	}

	fmt.Printf("Method: %s, Path: %s, Version: %s\n", method, path, version)
	fmt.Printf("Headers: %+v\n", headers)
	fmt.Printf("Body: %s\n", body)

	if subpath, ok := strings.CutPrefix(path, "/files/"); ok {
		switch method {
		case "GET":
			filecontents, filesize := readFile(fmt.Sprintf("/tmp/data/codecrafters.io/http-server-tester/%s", subpath))
			if filecontents == "" && filesize == 0 {
				conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
				return
			}
			response := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\nContent-Length: %d\r\n\r\n%s", filesize, filecontents)
			conn.Write([]byte(response))
			return
		case "POST":
			err := writeFile(fmt.Sprintf("/tmp/data/codecrafters.io/http-server-tester/%s", subpath), body)
			if err != nil {
				conn.Write([]byte("HTTP/1.1 500  Internal Server Error\r\n\r\n"))

			}
			conn.Write([]byte("HTTP/1.1 201 Created\r\n\r\n"))
			return

		}

	}

	// Handle different routes
	if after, ok := strings.CutPrefix(path, "/echo/"); ok {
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
}

func readFile(filename string) (string, int64) {
	var fileContents string
	file, err := os.Open(filename)
	if err != nil {
		log.Printf("Failed to open file: %s", err)
		return "", 0
	}

	fileSize, err := file.Stat()

	if err != nil {
		log.Printf("Failed to check filesize: %s", err)
		return "", 0

	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		fileContents += line
	}
	if err := scanner.Err(); err != nil {
		log.Printf("Failed to reading file: %s", err)
		return "", 0

	}

	return fileContents, fileSize.Size()
}

func writeFile(filePath, data string) error {
	return os.WriteFile(filePath, []byte(data), 0644)
}
