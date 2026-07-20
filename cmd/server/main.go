package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/ricoputrap/greeting"
)

type api struct {
	addr         string
	mu           sync.Mutex
	requestCount int
}

func (s *api) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		switch r.URL.Path {
		case "/":
			pointerExploration()

			msg := greeting.Hello(greeting.DefaultName)
			w.Write([]byte(msg))
			return
		case "/count":
			s.mu.Lock()
			s.requestCount++
			count := s.requestCount
			s.mu.Unlock()

			w.Write([]byte(fmt.Sprintf("request count: %d", count)))
			return
		case "/users":
			w.Write([]byte("users page"))
			return

		default:
			w.Write([]byte("404 page"))
			return
		}

	default:
		w.Write([]byte("Unsupported method"))
		return
	}
}

func main() {
	s := &api{addr: ":8080"}

	if err := http.ListenAndServe(s.addr, s); err != nil {
		log.Fatal(err)
	}
}
