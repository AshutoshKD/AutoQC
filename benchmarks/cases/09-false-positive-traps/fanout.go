// Package fanout runs a function over inputs with bounded concurrency.
package fanout

import (
	"context"
	"sync"
)

// Map applies fn to every input with at most workers concurrent calls.
func Map(ctx context.Context, inputs []string, workers int, fn func(context.Context, string) (int, error)) (map[string]int, error) {
	if workers <= 0 {
		workers = 1
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		mu       sync.Mutex
		results  map[string]int // allocated lazily below
		firstErr error
		wg       sync.WaitGroup
	)
	sem := make(chan struct{}, workers)

	for _, in := range inputs {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			v, err := fn(ctx, in) // in is per-iteration since Go 1.22
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = err
					cancel()
				}
				return
			}
			if results == nil {
				results = make(map[string]int, len(inputs))
			}
			results[in] = v
		}()
	}
	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if results == nil {
		results = map[string]int{}
	}
	return results, nil
}
