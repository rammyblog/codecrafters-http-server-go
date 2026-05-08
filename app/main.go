package main

import (
	"fmt"
	"io"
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
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		_, err = conn.Read(tmp)
		if err != nil {
			if err != io.EOF {
				fmt.Println("read error:", err)
			}
			break
		}
		resultSteing := string(tmp)

		path := strings.Split(resultSteing, "\r\n")
		if len(path) > 0 {
			conn.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))

		}
		conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
	}

}
