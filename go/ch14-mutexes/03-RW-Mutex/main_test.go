package main

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

func Test(t *testing.T) {
	type testCase struct {
		emails             map[string]int
		checkEmail         string
		resetEmail         string
		expectedVal        int
		expectedTotal      int
		expectedAfterReset int
	}

	runCases := []testCase{
		{
			emails:             map[string]int{"norman@bates.com": 23, "marion@bates.com": 67},
			checkEmail:         "norman@bates.com",
			resetEmail:         "norman@bates.com",
			expectedVal:        23,
			expectedTotal:      90,
			expectedAfterReset: 67,
		},
		{
			emails:             map[string]int{"sam@bates.com": 45, "lila@bates.com": 15},
			checkEmail:         "lila@bates.com",
			resetEmail:         "lila@bates.com",
			expectedVal:        15,
			expectedTotal:      60,
			expectedAfterReset: 45,
		},
	}

	submitCases := append(runCases, []testCase{
		{
			emails:             map[string]int{"norman@bates.com": 12},
			checkEmail:         "ghost@bates.com",
			resetEmail:         "ghost@bates.com",
			expectedVal:        0,
			expectedTotal:      12,
			expectedAfterReset: 12,
		},
		{
			emails:             map[string]int{"norman@bates.com": 60, "marion@bates.com": 45, "lila@bates.com": 35, "sam@bates.com": 60},
			checkEmail:         "sam@bates.com",
			resetEmail:         "marion@bates.com",
			expectedVal:        60,
			expectedTotal:      200,
			expectedAfterReset: 155,
		},
	}...)

	testCases := runCases
	if withSubmit {
		testCases = submitCases
	}

	skipped := len(submitCases) - len(testCases)

	passCount := 0
	failCount := 0

	for _, test := range testCases {
		sc := safeCounter{
			counts: make(map[string]int),
			mu:     &sync.RWMutex{},
		}

		var wg sync.WaitGroup
		for email, count := range test.emails {
			for i := 0; i < count; i++ {
				wg.Add(1)
				go func(email string) {
					sc.inc(email)
					wg.Done()
				}(email)
			}
		}
		wg.Wait()

		actualVal, errMsg := verifyRead(sc, "val", func() int {
			return sc.val(test.checkEmail)
		})
		var actualTotal int
		if errMsg == "" {
			actualTotal, errMsg = verifyRead(sc, "total", sc.total)
		}
		if errMsg == "" {
			errMsg = checkBlocks(sc.mu, sc.mu.RLock, sc.mu.RUnlock, "reset", "read", func() {
				sc.reset(test.resetEmail)
			})
		}
		if errMsg == "" {
			if _, exists := sc.counts[test.resetEmail]; exists {
				errMsg = fmt.Sprintf("reset(%q) left the key in the map", test.resetEmail)
			}
		}

		inputs := fmt.Sprintf(
			"  increments:\n%s\n  operations: val(%q), total(), reset(%q)",
			formatCounts(test.emails), test.checkEmail, test.resetEmail,
		)

		if errMsg != "" {
			failCount++
			t.Errorf("---------------------------------\nTest failed:\n%s\n  error:      %v\n", inputs, errMsg)
			continue
		}

		actualResetVal := sc.val(test.resetEmail)
		actualAfterReset := sc.total()

		details := fmt.Sprintf(
			"%s\n  expected:   val=%v, total=%v | after reset: val=0, total=%v\n  actual:     val=%v, total=%v | after reset: val=%v, total=%v",
			inputs,
			test.expectedVal, test.expectedTotal, test.expectedAfterReset,
			actualVal, actualTotal, actualResetVal, actualAfterReset,
		)

		if actualVal != test.expectedVal ||
			actualTotal != test.expectedTotal ||
			actualResetVal != 0 ||
			actualAfterReset != test.expectedAfterReset {
			failCount++
			t.Errorf("---------------------------------\nTest failed:\n%s\n", details)
		} else {
			passCount++
			fmt.Printf("---------------------------------\nTest passed:\n%s\n", details)
		}
	}

	fmt.Println("---------------------------------")
	if skipped > 0 {
		fmt.Printf("%d passed, %d failed, %d skipped\n", passCount, failCount, skipped)
	} else {
		fmt.Printf("%d passed, %d failed\n", passCount, failCount)
	}
}

const (
	blockCheckWait = 20 * time.Millisecond
	opTimeout      = 500 * time.Millisecond
)

func verifyRead(sc safeCounter, name string, fn func() int) (int, string) {
	sc.mu.RLock()
	done := make(chan int, 1)
	go func() {
		done <- fn()
	}()
	var val int
	select {
	case val = <-done:
		sc.mu.RUnlock()
	case <-time.After(opTimeout):
		sc.mu.RUnlock()
		return 0, fmt.Sprintf("%s() blocked while another goroutine held a read lock", name)
	}
	if !sc.mu.TryLock() {
		return 0, fmt.Sprintf("%s() did not release its read lock", name)
	}
	sc.mu.Unlock()

	if errMsg := checkBlocks(sc.mu, sc.mu.Lock, sc.mu.Unlock, name, "write", func() {
		val = fn()
	}); errMsg != "" {
		return 0, errMsg
	}
	return val, ""
}

func checkBlocks(mu *sync.RWMutex, lock, unlock func(), name, held string, fn func()) string {
	lock()
	done := make(chan struct{}, 1)
	go func() {
		fn()
		done <- struct{}{}
	}()
	select {
	case <-done:
		unlock()
		return fmt.Sprintf("%s() did not block while a %s lock was held", name, held)
	case <-time.After(blockCheckWait):
		unlock()
	}
	select {
	case <-done:
	case <-time.After(opTimeout):
		return fmt.Sprintf("%s() timed out after %s lock was released", name, held)
	}
	if !mu.TryLock() {
		return fmt.Sprintf("%s() did not release its lock", name)
	}
	mu.Unlock()
	return ""
}

func formatCounts(emails map[string]int) string {
	keys := make([]string, 0, len(emails))
	for k := range emails {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	lines := make([]string, len(keys))
	for i, k := range keys {
		lines[i] = fmt.Sprintf("    - %s: %d", k, emails[k])
	}
	return strings.Join(lines, "\n")
}

// withSubmit is set at compile time depending
// on which button is used to run the tests
var withSubmit = true
