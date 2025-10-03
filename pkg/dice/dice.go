package dice

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
)

// Roll returns a random integer between 1 and 6, simulating a dice roll.
func Roll() (int, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(6)) // 0..5 range
	if err != nil {
		return 0, err
	}
	return int(n.Int64()) + 1, nil // shift to 1..6 range
}

// RollN returns n die rolls (each 1..6).
func RollN(n int) ([]int, error) {
	out := make([]int, n)
	for i := 0; i < n; i++ {
		v, err := Roll()
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// DigitsToKey converts rolls like []int{3,1,6,2,2} -> "31622".
func DigitsToKey(digits []int) string {
	var b strings.Builder
	for _, v := range digits {
		fmt.Fprint(&b, v)
	}
	return b.String()
}

// GenerateKeys creates `sets` keys, each made from `dice` rolls.
func GenerateKeys(sets, dice int) ([]string, error) {
	keys := make([]string, sets)
	for i := 0; i < sets; i++ {
		rolls, err := RollN(dice)
		if err != nil {
			return nil, err
		}
		keys[i] = DigitsToKey(rolls)
	}
	return keys, nil
}
