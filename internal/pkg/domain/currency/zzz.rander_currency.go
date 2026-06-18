package currency

import (
	"maps"
	"slices"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
)

// Rand возвращает рандомный Currency
func Rand(t *testing.T) Currency {
	t.Helper()

	return Currency{
		code: RandCode(t),
	}
}

// RandCode возвращает рандомный Code
func RandCode(t *testing.T) Code {
	t.Helper()

	storage := slices.Collect(maps.Keys(dictSign))
	return storage[gofakeit.IntRange(0, len(storage)-1)]
}
