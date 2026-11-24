package utils

import (
	"cmp"
	"errors"
	"maps"
	"slices"
)

func MapRevLookup[K comparable, V comparable](m map[K]V, value V) (K, error) {
	for key, v := range m {
		if v == value {
			return key, nil
		}
	}
	var zero K
	return zero, errors.New("value not found")
}

func MapGetValues[K comparable, V cmp.Ordered](m map[K]V) []V {
	return slices.Sorted(maps.Values(m))
}
