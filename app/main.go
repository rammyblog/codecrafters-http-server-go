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

		lines := strings.Split(requestData, "\r\n")
		if len(lines) == 0 {
			conn.Close()
			continue
		}

		requestLine := lines[0]

		parts := strings.Split(requestLine, " ")
		path := ""
		if len(parts) > 1 {
			path = parts[1]
		}

		fmt.Printf("Path requested: %s\n", path)

		if strings.Contains(path, "echo") {
			subpath := strings.Split(path, "/")[2]
			response := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", len(subpath), subpath)
			conn.Write([]byte(response))
		} else if path != "/" {
			conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))

		} else {
			conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
		}

		conn.Close()
	}

}
