package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	mobileapp "github.com/accordbible/mobile/go"
)

func main() {
	baseDir := flag.String("base-dir", "", "AccordBible data root (defaults to ACCORDBIBLE_HOME or ~/accordbible)")
	addr := flag.String("addr", "127.0.0.1:33356", "Listen address")
	flag.Parse()

	srv, err := mobileapp.StartServer(*baseDir, *addr)
	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
	fmt.Printf("AccordBible Mobile Go server listening on %s\n", srv.BaseURL)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	srv.Stop()
}
