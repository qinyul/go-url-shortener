package shortener

import (
	"errors"
	"strings"
)

const (
	alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	base     = uint64(len(alphabet))
)

// Encode transforms a database ID (uint64) into a short string.
// Optimized: Uses a fixed-size stack buffer to avoid heap allocations.
func Encode(id uint64) string {
	if id == 0 {
		return string(alphabet[0])
	}

	// The maximum value of a uint64 is 18,446,744,073,709,551,615.
	// In Base62, this fits into 11 characters (62^11 > max_uint64).
	// We use a fixed array [11]byte on the stack.
	var chars [11]byte
	i := 11

	for id > 0 {
		i--
		remainder := id % base
		chars[i] = alphabet[remainder]
		id = id / base
	}

	return string(chars[i:])
}

func Decode(token string) (uint64, error) {
	var id uint64

	for i := range token {
		char := token[i]
		index := strings.IndexByte(alphabet, char)

		if index == -1 {
			return 0, errors.New("invalid character in token")
		}

		id = id*base + uint64(index)
	}

	return id, nil
}
