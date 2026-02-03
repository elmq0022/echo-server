package main

import (
	"io"
	"log"
	"net"
)

var host string = "127.0.0.1"
var port string = "8080"

func main() {
	address := net.JoinHostPort(host, port)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("could not start server: %v", err)
	}
	defer listener.Close()
	log.Printf("server listening on %s", address)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}
		log.Printf("client connected: %s", conn.RemoteAddr())
		go handler(conn)
	}
}

func handler(conn net.Conn) {
	remoteAddr := conn.RemoteAddr().String()
	defer func() {
		conn.Close()
		log.Printf("client disconnected: %s", remoteAddr)
	}()

	buf := make([]byte, 1024)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			if err != io.EOF {
				log.Printf("read error from %s: %v", remoteAddr, err)
			}
			return
		}
		if _, err := conn.Write(buf[:n]); err != nil {
			log.Printf("write error to %s: %v", remoteAddr, err)
			return
		}
	}
}
