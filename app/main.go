package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
)

const CLRF = "\r\n"
const STATIC_FILES = ""

func getSupportedRoutes() []string {
	return []string{"/", "echo", "user-agent", "files"}
}

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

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
		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 1024)
	_, err := conn.Read(buf)
	if err != nil {
		fmt.Println("Error reading from connection: ", err.Error())
	}

	req := string(buf)
	lines := strings.Split(req, CLRF)
	path := strings.Split(lines[0], " ")[1]
	// Grabs base path such as /echo/{val}
	basePath := strings.Split(path, "/")[1]

	var res string
	supportedRoutes := getSupportedRoutes()

	if slices.Contains(supportedRoutes, basePath) || slices.Contains(supportedRoutes, path) {
		switch basePath {
		case "echo":
			parameter := getParameter(path)
			res = "HTTP/1.1 200 OK" + CLRF + "Content-Type: text/plain" + CLRF + "Content-Length: " + strconv.Itoa(len(parameter)) + CLRF + CLRF + parameter
		case "user-agent":
			for _, val := range lines {
				if strings.Contains(strings.ToLower(val), "user-agent") {
					userAgent := strings.Split(val, " ")[1]
					res = "HTTP/1.1 200 OK" + CLRF + "Content-Type: text/plain" + CLRF + "Content-Length: " + strconv.Itoa(len(userAgent)) + CLRF + CLRF + userAgent
				}
			}
		case "files":
			fileName := getParameter(path)
			data := readFile(fileName)
			if len(data) > 0 {
				res = "HTTP/1.1 200 OK" + CLRF + "Content-Type: application/octet-stream" + CLRF + "Content-Length: " + strconv.Itoa(len(data)) + CLRF + CLRF + data
			} else {
				res = "HTTP/1.1 404 Not Found" + CLRF + CLRF
			}

		default:
			res = "HTTP/1.1 200 OK" + CLRF + CLRF
		}

	} else {
		res = "HTTP/1.1 404 Not Found" + CLRF + CLRF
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

func readFile(file string) string {
	dirPath := "." // Current directory

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		log.Fatalf("Failed to read directory: %v", err)
	}

	fmt.Printf("Contents of directory '%s':\n", dirPath)
	for _, entry := range entries {
		fmt.Println(entry.Name())
	}

	b, err := os.ReadFile(STATIC_FILES + file)
	if err != nil {
		fmt.Println("Error opening file: ", err.Error())
		return ""
	}

	return string(b)

}
