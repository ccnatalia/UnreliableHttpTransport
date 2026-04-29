package main

import (
	"fmt"
	"log"
	"net/http"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"utp"
)

func main() {
	srv := utp.NewServer()

	// Echo: forward all received data back to client
	go func() {
		for msg := range srv.In {
			srv.Out <- append(fmt.Appendf(nil, "I got: "), msg...)
		}
	}()

	// Start h2c server (HTTP/2 cleartext, no TLS needed)
	h2s := &http2.Server{}
	httpSrv := &http.Server{
		Addr:    ":8080",
		Handler: h2c.NewHandler(srv, h2s),
	}
	log.Println("server listening on :8080 (h2c)")
	if err := httpSrv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
