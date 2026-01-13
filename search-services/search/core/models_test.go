package core

import (
	"strconv"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewIndex(t *testing.T) {
	idx := NewIndex()
	require.NotNil(t, idx, "Index should not be nil")
	assert.NotNil(t, idx.index, "Internal map should be initialized")
}

func TestIndexClear(t *testing.T) {
	idx := NewIndex()
	idx.index["test"] = []int{1, 2, 3}
	idx.Clear()

	assert.Empty(t, idx.index, "Interanl map should be empty")
}

func TestIndexClearConcurrency(t *testing.T) {
	idx := NewIndex()
	idx.index["test"] = []int{1, 2, 3}

	concurrency := 100
	var wg sync.WaitGroup
	for range concurrency {
		wg.Go(func() {
			idx.Clear()
		})
	}

	wg.Wait()
	assert.Empty(t, idx.index, "Interanl map should be empty")
}

func TestIndexPut(t *testing.T) {
	idx := NewIndex()
	keys := []string{"test1", "test2"}
	idx.Put(1, keys)
	assert.NotEmpty(t, idx.index)
	for _, key := range keys {
		assert.Equal(t, []int{1}, idx.index[key])
	}
}

func TestIndexPutConcurrency(t *testing.T) {
	idx := NewIndex()

	concurrency := 100
	var wg sync.WaitGroup
	for i := range concurrency {
		wg.Go(func() {
			idx.Put(1, []string{strconv.Itoa(i)})
		})
	}
	wg.Wait()
	assert.NotEmpty(t, idx.index)
	assert.Len(t, idx.index, concurrency, "Should have exactly %d keys", concurrency)
}

func TestIndexGet(t *testing.T) {
	idx := NewIndex()
	key, want := "test", []int{1, 2, 3}
	idx.index[key] = want
	assert.Equal(t, want, idx.Get(key))
}

func TestIndexGetConcurrency(t *testing.T) {
	idx := NewIndex()
	key, want := "test", []int{1, 2, 3}
	idx.index[key] = want

	concurrency := 100
	var wg sync.WaitGroup
	for range concurrency {
		wg.Go(func() {
			assert.Equal(t, want, idx.Get(key))
		})
	}
	wg.Wait()
}

func TestIndexMixedConcurrency(t *testing.T) {
	idx := NewIndex()

	const concurrency = 1000
	var wg sync.WaitGroup
	for i := range concurrency {
		wg.Go(func() {
			if i%5 == 0 {
				idx.Put(i, []string{strconv.Itoa(i)})
			} else {
				_ = idx.Get(strconv.Itoa(i - i%5))
			}
		})
	}
	wg.Wait()
}
