package main

import (
	"bytes"
	"flag"
	"fmt"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
)

const CRLF = "\r\n"

func getSupportedRoutes() []string {
	return []string{"/", "echo", "user-agent", "files"}
}

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")
	directory := flag.String("directory", "", "Directory to serve files from")

	flag.Parse()

	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}

	defer l.Close()
	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		go handleClient(conn, *directory)
	}
}

func handleClient(conn net.Conn, directory string) {
	defer conn.Close()
	buf := make([]byte, 1024)
	_, err := conn.Read(buf)
	if err != nil {
		fmt.Println("Error reading from connection: ", err.Error())
	}

	req := string(buf)
	lines := strings.Split(req, CRLF)
	path := strings.Split(lines[0], " ")[1]
	// Grabs base path such as /echo/{val}
	basePath := strings.Split(path, "/")[1]

	var res string
	supportedRoutes := getSupportedRoutes()

	if slices.Contains(supportedRoutes, basePath) || slices.Contains(supportedRoutes, path) {
		switch basePath {
		case "echo":
			parameter := getParameter(path)
			res = "HTTP/1.1 200 OK" + CRLF + "Content-Type: text/plain" + CRLF + "Content-Length: " + strconv.Itoa(len(parameter)) + CRLF + CRLF + parameter
		case "user-agent":
			for _, val := range lines {
				if strings.Contains(strings.ToLower(val), "user-agent") {
					userAgent := strings.Split(val, " ")[1]
					res = "HTTP/1.1 200 OK" + CRLF + "Content-Type: text/plain" + CRLF + "Content-Length: " + strconv.Itoa(len(userAgent)) + CRLF + CRLF + userAgent
				}
			}
		case "files":
			requestType := strings.Split(lines[0], " ")[0]
			switch requestType {
			case "GET":
				fileName := getParameter(path)
				data := readFile(directory, fileName)
				if len(data) > 0 {
					res = "HTTP/1.1 200 OK" + CRLF + "Content-Type: application/octet-stream" + CRLF + "Content-Length: " + strconv.Itoa(len(data)) + CRLF + CRLF + data
				} else {
					res = "HTTP/1.1 404 Not Found" + CRLF + CRLF
				}
			case "POST":
				fileName := getParameter(path)
				body := lines[len(lines)-1]
				err := writeFile(directory, fileName, body)
				if err != nil {
					res = "HTTP/1.1 500 Internal Server Error" + CRLF + CRLF
					return
				}
				res = "HTTP/1.1 201 Created" + CRLF + CRLF
			}
		default:
			res = "HTTP/1.1 200 OK" + CRLF + CRLF
		}

	} else {
		res = "HTTP/1.1 404 Not Found" + CRLF + CRLF
	}

	_, err = conn.Write([]byte(res))
	if err != nil {
		fmt.Println("Error writing to connection: ", err.Error())
	}
}

// Returns /path/{val}
func getParameter(p string) string {
	return strings.Split(p, "/")[2]
}

func readFile(directory string, file string) string {
	b, err := os.ReadFile(directory + file)
	if err != nil {
		fmt.Println("Error opening file: ", err.Error())
		return ""
	}
	return string(b)
}

func writeFile(directory string, file string, data string) error {
	b := []byte(data)
	cb := bytes.ReplaceAll(b, []byte{'\x00'}, []byte{})
	err := os.WriteFile(directory+file, cb, 0644)
	if err != nil {
		fmt.Println("Error writing file: ", err.Error())
		return err
	}
	return nil
}
