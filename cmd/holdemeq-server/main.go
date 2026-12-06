// Command holdemeq-server serves hold'em equity calculations over HTTP.
//
//	curl -X POST localhost:8080/equity -d '{"Hand1":"AsKd","Hand2":"QhQc","Board":"AhKsTc"}'
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/johannm/holdemeq/pkg/eval"
)

const maxBodyBytes = 1 << 12

type payload struct {
	Hand1 string
	Hand2 string
	Board string
}

type result struct {
	Hand1  string
	Hand2  string
	Board  string
	N      int
	Win    int
	Lose   int
	Draw   int
	Equity float64
}

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	n := flag.Int("n", 100000, "number of simulated deals per request")
	flag.Parse()

	srv := &http.Server{
		Addr:              *addr,
		Handler:           newMux(*n),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("listening on %s", *addr)
	log.Fatal(srv.ListenAndServe())
}

func newMux(n int) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /equity", func(w http.ResponseWriter, req *http.Request) {
		handleEquity(w, req, n)
	})
	return mux
}

func handleEquity(w http.ResponseWriter, req *http.Request, n int) {
	var d payload
	dec := json.NewDecoder(http.MaxBytesReader(w, req.Body, maxBodyBytes))
	if err := dec.Decode(&d); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	hand1, hand2, board, err := parseDeal(d)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	win, lose, draw := eval.CalculateHoldemEquity(hand1, hand2, board, n)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result{
		Hand1:  toStr(hand1),
		Hand2:  toStr(hand2),
		Board:  toStr(board),
		N:      n,
		Win:    win,
		Lose:   lose,
		Draw:   draw,
		Equity: (float64(win) + 0.5*float64(draw)) / float64(n),
	})
}

func parseDeal(d payload) (hand1, hand2, board []eval.Card, err error) {
	if hand1, err = eval.ParseStr(d.Hand1); err != nil {
		return
	}
	if hand2, err = eval.ParseStr(d.Hand2); err != nil {
		return
	}
	if board, err = eval.ParseStr(d.Board); err != nil {
		return
	}
	err = eval.ValidateDeal(hand1, hand2, board)
	return
}

func toStr(cards []eval.Card) string {
	var s string
	for _, c := range cards {
		s += c.ToStr()
	}
	return s
}
