package util

import (
	"crypto/rand"
	"math/big"
)

const (
	IDAlphabet      = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"
	DefaultIDLength = 8
)

// RandID generates a random ID of given length using crypto/rand.
func RandID(n int) (string, error) {
	if n <= 0 {
		n = DefaultIDLength
	}
	var out = make([]byte, n)
	max := big.NewInt(int64(len(IDAlphabet)))
	for i := 0; i < n; i++ {
		r, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = IDAlphabet[r.Int64()]
	}
	return string(out), nil
}
