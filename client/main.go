package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"golang.org/x/net/http2"

	"utp"
)

func main() {
	h2cTransport := &http2.Transport{
		AllowHTTP: true,
		DialTLSContext: func(ctx context.Context, network, addr string, _ *tls.Config) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, addr)
		},
	}
	client := utp.NewClient("http://localhost:8080", &http.Client{Transport: h2cTransport})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	go client.Run(ctx)

	// ---- Test data ----
	testData := [][]byte{
		[]byte("Hello, HTTP/2!"),
		[]byte("Second message"),
		[]byte("Short"),
		[]byte("The quick brown fox jumps over the lazy dog"),
		make([]byte, 1000), // 1 KB binary payload
		make([]byte, 4096), // 4 KB
	}

	// Send all
	for _, msg := range testData {
		client.In <- msg
	}
	log.Printf("sent %d messages", len(testData))

	// Receive & verify
	received := 0
	timeout := time.After(5 * time.Second)
	for received < len(testData) {
		select {
		case msg := <-client.Out:
			received++
			fmt.Printf("[%d/%d] len=%-5d %q\n",
				received, len(testData), len(msg), truncate(msg, 50))
		case <-timeout:
			log.Fatalf("timeout: received %d/%d", received, len(testData))
		}
	}

	fmt.Println("all messages echoed successfully")
}

func truncate(b []byte, max int) string {
	if len(b) > max {
		return string(b[:max]) + "..."
	}
	return string(b)
}
