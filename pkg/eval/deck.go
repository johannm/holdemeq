package eval

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
)

const numCards = 52

type Card struct {
	Rank int // 0, 1, 2, ..., 10, 11, 12 <=> deuce, trey, four, ..., queen, king, ace
	Suit int // 0 == club, 1 == diamond, 2 == heart, 3 == spade
}

const (
	rankChars = "23456789TJQKA"
	suitChars = "cdhs"
)

// ParseStr parses a string of concatenated cards such as "AsKd" or "AhKsTc".
// Ranks are 2-9, T, J, Q, K, A (case-insensitive); suits are c, d, h, s.
func ParseStr(s string) ([]Card, error) {
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("invalid cards %q: expected pairs of rank and suit, e.g. AsKd", s)
	}
	cards := make([]Card, 0, len(s)/2)
	for i := 0; i < len(s); i += 2 {
		c, err := parseCard(s[i : i+2])
		if err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, nil
}

func parseCard(s string) (Card, error) {
	rank := strings.IndexByte(rankChars, strings.ToUpper(s[0:1])[0])
	suit := strings.IndexByte(suitChars, strings.ToLower(s[1:2])[0])
	if rank < 0 || suit < 0 {
		return Card{}, fmt.Errorf("invalid card %q", s)
	}
	return Card{Rank: rank, Suit: suit}, nil
}

// ValidateDeal checks that both hands have two cards, the board has 0, 3, 4
// or 5 cards, and no card appears twice.
func ValidateDeal(hand1, hand2, board []Card) error {
	if len(hand1) != 2 || len(hand2) != 2 {
		return errors.New("each hand must have exactly 2 cards")
	}
	switch len(board) {
	case 0, 3, 4, 5:
	default:
		return fmt.Errorf("board must have 0, 3, 4 or 5 cards, got %d", len(board))
	}
	seen := make(map[Card]bool)
	for _, group := range [][]Card{hand1, hand2, board} {
		for _, c := range group {
			if seen[c] {
				return fmt.Errorf("card %s appears more than once", c.ToStr())
			}
			seen[c] = true
		}
	}
	return nil
}

func (c *Card) ToStr() string {
	var rank, suit rune
	switch c.Rank {
	case 12:
		rank = 'A'
	case 11:
		rank = 'K'
	case 10:
		rank = 'Q'
	case 9:
		rank = 'J'
	case 8:
		rank = 'T'
	case 7:
		rank = '9'
	case 6:
		rank = '8'
	case 5:
		rank = '7'
	case 4:
		rank = '6'
	case 3:
		rank = '5'
	case 2:
		rank = '4'
	case 1:
		rank = '3'
	case 0:
		rank = '2'
	}
	switch c.Suit {
	case 3:
		suit = 's'
	case 2:
		suit = 'h'
	case 1:
		suit = 'd'
	case 0:
		suit = 'c'
	}
	return string(rank) + string(suit)
}

type deck struct {
	cards []Card
}

func createDeck() deck {
	var deck deck
	deck.cards = make([]Card, numCards)
	for i := range deck.cards {
		rank := i % 13
		suit := i % 4
		deck.cards[i] = Card{Rank: rank, Suit: suit}
	}
	return deck
}

func (d *deck) shuffle(r *rand.Rand) {
	for i := 0; i < len(d.cards)-1; i++ {
		j := r.Intn(len(d.cards)-i) + i
		d.cards[i], d.cards[j] = d.cards[j], d.cards[i]
	}
}

func (d *deck) dealOne() Card {
	var card Card
	card, d.cards = d.cards[0], d.cards[1:]
	return card
}

func (d *deck) remove(card Card) {
	for i, c := range d.cards {
		if card == c {
			d.cards = append(d.cards[:i], d.cards[i+1:]...)
		}
	}
}

func (d deck) len() int {
	return len(d.cards)
}

func (d *deck) toStr() string {
	var s string
	for _, c := range d.cards {
		s += c.ToStr()
	}
	return s
}
