package main

import (
	"sync"
	"time"
)

type safeCounter struct {
	counts map[string]int
	mu     *sync.RWMutex // ?
}

func (sc safeCounter) val(key string) int {
	sc.mu.RLock()         // ?
	defer sc.mu.RUnlock() // ?
	return sc.counts[key]
}

func (sc safeCounter) total() int {
	sc.mu.RLock()
	sum := 0
	for _, count := range sc.counts{
		sum += count
	}
	defer sc.mu.RUnlock()
	return sum
	
	
}

func (sc safeCounter) reset(key string) {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	delete(sc.counts, key)
	
}

// don't touch below this line

func (sc safeCounter) inc(key string) {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	sc.slowIncrement(key)
}

func (sc safeCounter) slowIncrement(key string) {
	tempCounter := sc.counts[key]
	time.Sleep(time.Microsecond)
	tempCounter++
	sc.counts[key] = tempCounter
}
