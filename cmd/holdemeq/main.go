// Command holdemeq estimates the equity of two Texas hold'em hands.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/johannm/holdemeq/pkg/eval"
)

func main() {
	n := flag.Int("n", 1000000, "number of simulated deals")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: holdemeq [-n deals] HAND1 HAND2 [BOARD]\n\nExample: holdemeq AsKd QhQc AhKsTc\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	args := flag.Args()
	if len(args) < 2 || len(args) > 3 || *n <= 0 {
		flag.Usage()
		os.Exit(2)
	}

	hand1, hand2, board, err := parseDeal(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "holdemeq:", err)
		os.Exit(1)
	}

	win, lose, draw := eval.CalculateHoldemEquity(hand1, hand2, board, *n)
	total := float64(*n)
	fmt.Printf("n: %v, win: %v, lose: %v, draw: %v\n", *n, float64(win)/total, float64(lose)/total, float64(draw)/total)
	fmt.Printf("equity: %v\n", (float64(win)+0.5*float64(draw))/total)
}

func parseDeal(args []string) (hand1, hand2, board []eval.Card, err error) {
	if hand1, err = eval.ParseStr(args[0]); err != nil {
		return
	}
	if hand2, err = eval.ParseStr(args[1]); err != nil {
		return
	}
	if len(args) == 3 {
		if board, err = eval.ParseStr(args[2]); err != nil {
			return
		}
	}
	err = eval.ValidateDeal(hand1, hand2, board)
	return
}
