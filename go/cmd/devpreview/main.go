package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	mobileapp "github.com/accordbible/mobile/go"
)

// devpreview runs the internal mobile WebView loopback bridge on 127.0.0.1 so
// developers can preview the mobile UI in a desktop browser during development.
// For remote AI agents, run the standalone AccordBible Agent Server (github.com/accordbible/agents).
func main() {
	baseDir := flag.String("base-dir", "", "AccordBible data root (defaults to ACCORDBIBLE_HOME or ~/accordbible)")
	port := flag.Int("port", 33356, "Localhost port for browser dev preview")
	flag.Parse()

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	if !strings.HasPrefix(addr, "127.0.0.1:") {
		log.Fatalf("devpreview only binds to 127.0.0.1")
	}

	srv, err := mobileapp.StartServer(*baseDir, addr)
	if err != nil {
		log.Fatalf("failed to start mobile devpreview: %v", err)
	}
	fmt.Printf("AccordBible Mobile dev preview bridge listening on %s (loopback only)\n", srv.BaseURL)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	srv.Stop()
}
