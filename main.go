package main

import (
	"fmt"
	"log"
	"net"
	_ "net/http/pprof"
	"runtime"
	"time"
)

func processConnection(conn net.Conn) {
	buffer := make([]byte, 1024)
	//This is a blocking/wait call, it holds until the client sends some data to be read, happens after connecting
	_, err := conn.Read(buffer)
	if err != nil {
		log.Fatal("Error reading from connection")
	}

	fmt.Println(string(buffer))

	time.Sleep(1 * time.Second)
	conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\nSending from the tcp connection\r\n"))
	conn.Close()

}

func main() {

	var m1, m2 runtime.MemStats

	runtime.ReadMemStats(&m1)

	fmt.Println("TCP server listening: ")
	//1. This process should listen to a specific port
	listener, err := net.Listen("tcp", ":4321")
	if err != nil {
		log.Fatal("Error listening at port :4321")
	}
	fmt.Println(listener.Addr().String())
	for {
		//2. This is a blocking call, it "waits" for a client to connect to our tcp server's port

		connection, err := listener.Accept()
		if err != nil {
			log.Fatal("Error listening at port :4321")
		}

		runtime.ReadMemStats(&m2)
		diff := m2.Alloc - m1.Alloc
		fmt.Println("Memory used: ", diff, "bytes")
		fmt.Println("Processing connection")
		processConnection(connection)
		fmt.Println("Exited server")
	}
}
