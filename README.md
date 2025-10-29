## TCP server in golang

This is a simple transmission control protocol server:

- Accepts connections and listens using the net package
- Creates new tcp requests in seperate go routines
- Limiting the threadpool or in go's case the go routine pool by worker pools
- Connection timeouts for each request to read and write

Run the go code:

```bash
go run main.go
```

Test the server using `wrk` tool or any tool could be used:

```bash
wrk -t4 -c100 -d10 http://localhost:4321
```
