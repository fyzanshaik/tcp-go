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
	defer conn.Close()

	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	conn.SetWriteDeadline(time.Now().Add(2 * time.Second))

	buffer := make([]byte, 1024)
	//This is a blocking/wait call, it holds until the client sends some data to be read, happens after connecting
	_, err := conn.Read(buffer)
	if err != nil {
		fmt.Println("Error reading:", err)
		return
	}

	fmt.Println(string(buffer))

	time.Sleep(1 * time.Second)
	response := "HTTP/1.1 200 OK\r\nContent-Length: 5\r\n\r\nHello"
	_, err = conn.Write([]byte(response))
	if err != nil {
		fmt.Println("Error writing:", err)
	}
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
	defer listener.Close()
	fmt.Println(listener.Addr().String())

	//Creating worker pools to limit the number of go routines being spawned

	maxWorkers := 500
	workerPool := make(chan struct{}, maxWorkers)

	for {
		//2. This is a blocking call, it "waits" for a client to connect to our tcp server's port

		connection, err := listener.Accept()
		if err != nil {
			log.Fatal("Error listening at port :4321")
		}

		workerPool <- struct{}{}

		runtime.ReadMemStats(&m2)
		diff := m2.Alloc - m1.Alloc
		fmt.Println("Cumulative memory used: ", diff, "bytes")

		m1 = m2

		go func(conn net.Conn) {
			fmt.Println("Processing connection")
			processConnection(conn)
			<-workerPool
		}(connection)
	}
}
