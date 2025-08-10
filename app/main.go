package main

import (
	"bytes"
	"compress/gzip"
	"flag"
	"fmt"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Response struct {
	Protocol        string
	ResponseCode    string
	ResponseMessage string
	Header          []string
	Body            []byte
}

const CRLF = "\r\n"

func getSupportedRoutes() []string {
	return []string{"/", "echo", "user-agent", "files"}
}

func getSupportedCompression() []string {
	return []string{"gzip"}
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
	resObj := Response{
		Protocol: "HTTP/1.1",
	}

	supportedRoutes := getSupportedRoutes()

	compress := checkCompressionScheme(lines)

	if slices.Contains(supportedRoutes, basePath) || slices.Contains(supportedRoutes, path) {
		switch basePath {
		case "echo":
			parameter := getParameter(path)
			resObj.ResponseCode = "200"
			resObj.ResponseMessage = "OK"
			var contentLength int
			if compress == true {
				compressedData := compressBody(parameter)
				resObj.Body = append([]byte(CRLF+CRLF), compressedData...)
				resObj.Header = append(resObj.Header, "Content-Encoding: gzip")
				contentLength = len(compressedData)
			} else {
				resObj.Body = []byte(CRLF + CRLF + parameter)
				contentLength = len(parameter)
			}
			resObj.Header = append(resObj.Header, "Content-Type: text/plain", "Content-Length: "+strconv.Itoa(contentLength))

		case "user-agent":
			for _, val := range lines {
				if strings.Contains(strings.ToLower(val), "user-agent") {
					colonIndex := strings.Index(val, ":")
					if colonIndex != -1 {
						userAgent := strings.TrimSpace(val[colonIndex+1:])
						resObj.ResponseCode = "200"
						resObj.ResponseMessage = "OK"
						resObj.Header = append(resObj.Header, "Content-Type: text/plain", "Content-Length: "+strconv.Itoa(len(userAgent)))
						resObj.Body = []byte(CRLF + CRLF + userAgent)
						break
					}
				}
			}
		case "files":
			requestType := strings.Split(lines[0], " ")[0]
			switch requestType {
			case "GET":
				fileName := getParameter(path)
				data := readFile(directory, fileName)
				if len(data) > 0 {
					resObj.ResponseCode = "200"
					resObj.ResponseMessage = "OK"
					resObj.Header = append(resObj.Header, "Content-Type: application/octet-stream", "Content-Length: "+strconv.Itoa(len(data)))
					resObj.Body = []byte(CRLF + CRLF + data)
				} else {
					resObj.ResponseCode = "404"
					resObj.ResponseMessage = "Not Found"
					resObj.Body = []byte(CRLF + CRLF)
				}
			case "POST":
				fileName := getParameter(path)
				body := lines[len(lines)-1]
				err := writeFile(directory, fileName, body)
				if err != nil {
					resObj.ResponseCode = "500"
					resObj.ResponseMessage = "Internal Server Error"
					resObj.Body = []byte(CRLF + CRLF)
					return
				}
				resObj.ResponseCode = "201"
				resObj.ResponseMessage = "Created"
				resObj.Body = []byte(CRLF + CRLF)
			}
		default:
			resObj.ResponseCode = "200"
			resObj.ResponseMessage = "OK"
			resObj.Body = []byte(CRLF + CRLF)
		}

	} else {
		resObj.ResponseCode = "404"
		resObj.ResponseMessage = "Not Found"
		resObj.Body = []byte(CRLF + CRLF)
	}
	res = createResponse(resObj)
	fmt.Println(res)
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

func createResponse(res Response) string {
	var response string

	response = res.Protocol + " " + res.ResponseCode + " " + res.ResponseMessage + CRLF + strings.Join(res.Header, CRLF) + string(res.Body)
	return response
}

/*
TODO: Add a struct for tracking supported compression and if supported, append to Header.
*/
func checkCompressionScheme(request []string) bool {
	for _, val := range request {
		if strings.Contains(val, "Accept-Encoding") {
			schemes := strings.Split(strings.Split(val, ":")[1], ",")
			for _, c := range schemes {
				if slices.Contains(getSupportedCompression(), strings.TrimSpace(c)) {
					return true
				}
			}
		}
	}
	return false
}

func compressBody(body string) []byte {
	var buf bytes.Buffer
	g := gzip.NewWriter(&buf)
	_, err := g.Write([]byte(body))
	if err != nil {
		fmt.Println("Error compressing body: ", err.Error())
		return []byte(body)
	}
	err = g.Close()
	if err != nil {
		fmt.Println("Error closing gzip writer: ", err.Error())
		return []byte(body)
	}
	return buf.Bytes()
}
