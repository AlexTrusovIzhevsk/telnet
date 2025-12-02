package main

import (
	"bufio"
	"flag"
	"io"
	"log"
	"os"
	"time"
)

func main() {
	host, port, timeout := getSettings()
	connection, err := NewConnect(host, port, timeout)
	if err != nil {
		return
	}

	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		defer func(connection *Connection) {
			err := connection.Close()
			if err != nil {
				log.Println(err)
			}
		}(connection)
		for scanner.Scan() {
			line := scanner.Text() + "\r\n"
			_, err = connection.WriteString(line)
			if err != nil {
				log.Println(err)
				return
			}
			err := connection.Flush()
			if err != nil {
				log.Println(err)
				return
			}
		}
	}()

	_, err = io.Copy(os.Stdout, connection.Reader)
	if err != nil && err != io.EOF {
		log.Println(err)
	}
}

func getSettings() (string, int, time.Duration) {
	var (
		host    = flag.String("host", "", "Host to connect to")
		port    = flag.Int("port", 0, "Port to connect to")
		timeout = flag.Int("timeout", 10, "Connection timeout")
	)
	flag.Parse()

	if *host == "" || *port == 0 {
		log.Fatal("Host and port must be specified")
	}

	timeoutDuration := time.Duration(*timeout) * time.Second
	return *host, *port, timeoutDuration
}
