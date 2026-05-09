package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

type Server struct {
	rootDir string
	req     Request
}

type Response struct {
	statusCode int
	statusText string
	headers    map[string]string
	body       string
}

type Request struct {
	method  string
	path    string
	version string
	headers map[string]string
	body    string
}

func main() {
	fmt.Println("Logs from your program will appear here!")

	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}
	srv := &Server{rootDir: "/tmp/data/codecrafters.io/http-server-tester"}

	for {
		conn, _ := l.Accept()
		go srv.handleReq(conn)
	}

}

func (s *Server) setRequest() {

}

func (s *Server) handleReq(conn net.Conn) {
	defer conn.Close()
	tmp := make([]byte, 1024)
	if tcpConn, ok := conn.(*net.TCPConn); ok {
		tcpConn.SetKeepAlive(true)
		tcpConn.SetKeepAlivePeriod(30 * time.Second) // Adjust as needed
	}

	for {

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

		s.req = Request{
			method:  method,
			path:    path,
			version: version,
			headers: headers,
			body:    body,
		}
		if headers["Connection"] == "Close" {
			defer conn.Close()
		}

		// fmt.Printf("Method: %s, Path: %s, Version: %s\n", method, path, version)
		// fmt.Printf("Headers: %+v\n", headers)
		// fmt.Printf("Body: %s\n", body)

		if subpath, ok := strings.CutPrefix(path, "/files/"); ok {
			switch method {
			case "GET":
				s.handleResponse(conn, s.serveFile(subpath))
				return
			case "POST":
				filePath := fmt.Sprintf("%s/%s", strings.TrimRight(s.rootDir, "/"), subpath)
				err := writeFile(filePath, body)
				if err != nil {
					s.handleResponse(conn, Response{
						statusCode: 500,
						statusText: "Internal Server Error",
					})
					return
				}
				s.handleResponse(conn, Response{
					statusCode: 201,
					statusText: "Created",
				})
				return
			}

		}

		if after, ok := strings.CutPrefix(path, "/echo/"); ok {
			subpath := after
			var encondingType string
			if headers["Accept-Encoding"] == "gzip" || strings.Contains(headers["Accept-Encoding"], "gzip") {
				encondingType = "gzip"
			}
			s.handleResponse(conn, Response{
				statusCode: 200,
				statusText: "OK",
				headers: map[string]string{
					"Content-Type":     "text/plain",
					"Content-Encoding": encondingType,
				},
				body: subpath,
			})

		} else if path == "/user-agent" {
			userAgent := headers["User-Agent"]
			if userAgent == "" {
				userAgent = "Unknown"
			}
			s.handleResponse(conn, Response{
				statusCode: 200,
				statusText: "OK",
				headers: map[string]string{
					"Content-Type": "text/plain",
				},
				body: userAgent,
			})

		} else if path != "/" {
			s.handleResponse(conn, Response{
				statusCode: 404,
				statusText: "Not Found",
			})
		} else {
			s.handleResponse(conn, Response{
				statusCode: 200,
				statusText: "OK",
			})
		}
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

func compressGzip(data string) string {
	var buf bytes.Buffer

	zw := gzip.NewWriter(&buf)

	_, err := zw.Write([]byte(data))
	if err != nil {
		log.Fatal(err)
	}

	if err := zw.Close(); err != nil {
		log.Fatal(err)
	}

	return buf.String()
}

func (s *Server) serveFile(subpath string) Response {
	filePath := fmt.Sprintf("%s/%s", strings.TrimRight(s.rootDir, "/"), strings.TrimLeft(subpath, "/"))
	filecontents, filesize := readFile(filePath)
	if filecontents == "" && filesize == 0 {
		return Response{
			statusCode: 404,
			statusText: "Not Found",
		}
	}
	return Response{
		statusCode: 200,
		statusText: "OK",
		headers: map[string]string{
			"Content-Type": "application/octet-stream",
		},
		body: filecontents,
	}
}

func (s *Server) handleResponse(conn net.Conn, resp Response) {
	if resp.headers == nil {
		resp.headers = map[string]string{}
	}
	close := strings.ToLower(s.req.headers["Connection"]) == "close"
	if resp.headers["Content-Encoding"] == "gzip" {
		resp.body = compressGzip(resp.body)
	}
	if close {
		resp.headers["Connection"] = "Close"

	}

	resp.headers["Content-Length"] = fmt.Sprintf("%d", len(resp.body))
	if _, ok := resp.headers["Content-Type"]; !ok {
		resp.headers["Content-Type"] = "text/plain"
	}
	builder := strings.Builder{}
	builder.WriteString(fmt.Sprintf("HTTP/1.1 %d %s\r\n", resp.statusCode, resp.statusText))
	for k, v := range resp.headers {
		if k != "" && v != "" {
			builder.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
		}
	}
	builder.WriteString("\r\n")
	builder.WriteString(resp.body)
	if close {
		conn.Write([]byte(builder.String()))
		conn.Close()
	}
	conn.Write([]byte(builder.String()))

}
