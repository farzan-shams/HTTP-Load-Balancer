package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

func main() {
	port := flag.String("port", "9001", "port to listen on")
	name := flag.String("name", "backend", "backend name, echoed in responses")
	failAfter := flag.Int("fail-after", 0, "if >0, start returning 500s after this many requests (simulates a crash)")
	flag.Parse()

	var reqCount int64

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		count := atomic.LoadInt64(&reqCount)
		if *failAfter > 0 && count >= int64(*failAfter) {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "ok")
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt64(&reqCount, 1)

		if *failAfter > 0 && count >= int64(*failAfter) {
			http.Error(w, fmt.Sprintf("backend %s: simulated failure", *name), http.StatusInternalServerError)
			return
		}

		time.Sleep(20 * time.Millisecond)

		fmt.Fprintf(w, "hello from backend %s (request #%d) - path=%s\n", *name, count, r.URL.Path)
	})

	addr := ":" + *port
	log.Printf("test backend %q listening on %s", *name, addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
