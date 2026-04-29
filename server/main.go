package main

import (
	"fmt"
	"log"
	"net/http"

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

	httpSrv := &http.Server{
		Addr:    ":80",
		Handler: srv,
	}
	log.Println("server listening on :80")
	if err := httpSrv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
