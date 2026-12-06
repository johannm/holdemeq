package eval

import (
	"math/rand"
	"reflect"
	"testing"
	"time"
)

func TestCreateDeck(t *testing.T) {
	deck1 := createDeck()
	deck2 := createDeck()
	if !reflect.DeepEqual(deck1, deck2) {
		t.Errorf("Expected decks to be equal after creation.")
	}
}

func TestCreateDeckSize(t *testing.T) {
	deck := createDeck()
	if res := len(deck.cards); res != 52 {
		t.Errorf("Expected value of %v, but was %v instead.", 52, res)
	}
}

func TestShuffle(t *testing.T) {
	s1 := rand.NewSource(time.Now().UnixNano())
	r1 := rand.New(s1)

	deck1 := createDeck()
	deck2 := createDeck()
	deck1.shuffle(r1)
	if res := len(deck1.cards); res != 52 {
		t.Errorf("Expected value of %v, but was %v instead.", 52, res)
	}
	if reflect.DeepEqual(deck1, deck2) {
		t.Errorf("Expected deck to be not equal after shuffle.")
	}
}

func TestDealOne(t *testing.T) {
	deck := createDeck()
	card := deck.dealOne()
	twoOfSpades := Card{Rank: 0, Suit: 0}
	if res := len(deck.cards); res != 51 {
		t.Errorf("Expected value of %v, but was %v instead.", 51, res)
	}
	if card != twoOfSpades {
		t.Errorf("Expected first card of unshuffled deck to be 2s")
	}
}

func TestRemove(t *testing.T) {
	deck := createDeck()
	card := Card{Rank: 0, Suit: 0}
	deck.remove(card)
	if res := len(deck.cards); res != 51 {
		t.Errorf("Expected value of %v, but was %v instead.", 51, res)
	}
	for _, c := range deck.cards {
		if c == card {
			t.Errorf("Expected removed card to equal 2s")
		}
	}
}

func TestParseStr(t *testing.T) {
	s := "8h9h2c"
	cards := []Card{Card{Rank: 6, Suit: 2}, Card{Rank: 7, Suit: 2}, Card{Rank: 0, Suit: 0}}
	if res, err := ParseStr(s); err != nil || !reflect.DeepEqual(res, cards) {
		t.Errorf("Expected value of %v, but was %v instead.", cards, res)
	}
}

func TestCardToStr(t *testing.T) {
	card := Card{Rank: 0, Suit: 0}
	if res := card.ToStr(); res != "2c" {
		t.Errorf("Expected value of %v, but was %v instead.", "2c", res)
	}
}

func TestDeckToStr(t *testing.T) {
	deckStr := "2c3d4h5s6c7d8h9sTcJdQhKsAc2d3h4s5c6d7h8s9cTdJhQsKcAd2h3s4c5d6h7s8c9dThJsQcKdAh2s3c4d5h6s7c8d9hTsJcQdKhAs"
	d := createDeck()
	if res := d.toStr(); res != deckStr {
		t.Errorf("Expected value of %v, but was %v instead.", deckStr, res)
	}
}

func TestParseStrErrors(t *testing.T) {
	for _, s := range []string{"A", "AsK", "Xs", "Ax", "1h"} {
		if _, err := ParseStr(s); err == nil {
			t.Errorf("ParseStr(%q): expected error", s)
		}
	}
	if cards, err := ParseStr("asTD"); err != nil || len(cards) != 2 {
		t.Errorf("ParseStr should accept lower-case ranks and upper-case suits, got %v, %v", cards, err)
	}
}

func TestValidateDeal(t *testing.T) {
	parse := func(s string) []Card {
		c, err := ParseStr(s)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	tests := []struct {
		h1, h2, board string
		ok            bool
	}{
		{"AsKd", "QhQc", "", true},
		{"AsKd", "QhQc", "AhKsTc", true},
		{"AsKd", "QhQc", "AhKsTcJs", true},
		{"AsKd", "QhQc", "AhKsTcJs2c", true},
		{"AsKd", "QhQc", "AhKs", false},
		{"As", "QhQc", "", false},
		{"AsKd", "AsQc", "", false},
		{"AsKd", "QhQc", "AhKsKd", false},
	}
	for _, tc := range tests {
		err := ValidateDeal(parse(tc.h1), parse(tc.h2), parse(tc.board))
		if (err == nil) != tc.ok {
			t.Errorf("ValidateDeal(%s, %s, %s) = %v, want ok=%v", tc.h1, tc.h2, tc.board, err, tc.ok)
		}
	}
}
