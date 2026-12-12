package chunk

import "errors"

// Chunk splits items into consecutive chunks of length size.
func Chunk[T any](items []T, size int) ([][]T, error) {
	if size <= 0 {
		return nil, errors.New("chunk: size must be positive")
	}
	result := [][]T{}
	for i := 0; i+size <= len(items); i += size {
		result = append(result, items[i:i+size:i+size])
	}
	return result, nil
}
