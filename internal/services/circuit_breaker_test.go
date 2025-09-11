package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewCircuitBreaker(t *testing.T) {
	threshold := 5
	timeout := 30 * time.Second

	cb := NewCircuitBreaker(threshold, timeout)

	assert.Equal(t, 0, cb.GetFailures())
	assert.Equal(t, threshold, cb.threshold)
	assert.Equal(t, timeout, cb.timeout)
	assert.False(t, cb.IsOpen())
}

func TestCircuitBreaker_RecordSuccess(t *testing.T) {
	cb := NewCircuitBreaker(3, 10*time.Second)

	// Record some failures first
	cb.RecordFailure()
	cb.RecordFailure()
	assert.Equal(t, 2, cb.GetFailures())
	assert.False(t, cb.IsOpen())

	// Record success should reset failures
	cb.RecordSuccess()
	assert.Equal(t, 0, cb.GetFailures())
	assert.False(t, cb.IsOpen())
}

func TestCircuitBreaker_RecordFailure(t *testing.T) {
	cb := NewCircuitBreaker(3, 10*time.Second)

	// Record failures up to threshold
	cb.RecordFailure()
	assert.Equal(t, 1, cb.GetFailures())
	assert.False(t, cb.IsOpen())

	cb.RecordFailure()
	assert.Equal(t, 2, cb.GetFailures())
	assert.False(t, cb.IsOpen())

	// Third failure should open the circuit
	cb.RecordFailure()
	assert.Equal(t, 3, cb.GetFailures())
	assert.True(t, cb.IsOpen())
}

func TestCircuitBreaker_IsOpen_AfterThreshold(t *testing.T) {
	cb := NewCircuitBreaker(2, 5*time.Second)

	// Circuit should be closed initially
	assert.False(t, cb.IsOpen())

	// Record failures up to threshold
	cb.RecordFailure()
	assert.False(t, cb.IsOpen())

	cb.RecordFailure()
	assert.True(t, cb.IsOpen())
}

func TestCircuitBreaker_IsOpen_AfterTimeout(t *testing.T) {
	cb := NewCircuitBreaker(1, 100*time.Millisecond)

	// Record failure to open circuit
	cb.RecordFailure()
	assert.True(t, cb.IsOpen())

	// Wait for timeout
	time.Sleep(150 * time.Millisecond)

	// Circuit should be closed after timeout
	assert.False(t, cb.IsOpen())
}

func TestCircuitBreaker_ConcurrentAccess(t *testing.T) {
	cb := NewCircuitBreaker(10, 1*time.Second)

	// Test concurrent failures
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			cb.RecordFailure()
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Circuit should be open
	assert.True(t, cb.IsOpen())
	assert.Equal(t, 10, cb.GetFailures())
}

func TestCircuitBreaker_ResetAfterSuccess(t *testing.T) {
	cb := NewCircuitBreaker(2, 1*time.Second)

	// Record failures to open circuit
	cb.RecordFailure()
	cb.RecordFailure()
	assert.True(t, cb.IsOpen())

	// Record success should reset
	cb.RecordSuccess()
	assert.False(t, cb.IsOpen())
	assert.Equal(t, 0, cb.GetFailures())
}

func TestCircuitBreaker_StateTransitions(t *testing.T) {
	cb := NewCircuitBreaker(2, 100*time.Millisecond)

	// Initial state: closed
	assert.False(t, cb.IsOpen())
	assert.Equal(t, 0, cb.GetFailures())

	// One failure: still closed
	cb.RecordFailure()
	assert.False(t, cb.IsOpen())
	assert.Equal(t, 1, cb.GetFailures())

	// Two failures: open
	cb.RecordFailure()
	assert.True(t, cb.IsOpen())
	assert.Equal(t, 2, cb.GetFailures())

	// Wait for timeout: half-open (closed)
	time.Sleep(150 * time.Millisecond)
	assert.False(t, cb.IsOpen())
	assert.Equal(t, 2, cb.GetFailures()) // Failures not reset until success

	// Success: fully closed
	cb.RecordSuccess()
	assert.False(t, cb.IsOpen())
	assert.Equal(t, 0, cb.GetFailures())
}

func TestCircuitBreaker_EdgeCases(t *testing.T) {
	t.Run("Zero threshold", func(t *testing.T) {
		cb := NewCircuitBreaker(0, 1*time.Second)
		// Should open immediately on any failure
		cb.RecordFailure()
		assert.True(t, cb.IsOpen())
	})

	t.Run("Negative threshold", func(t *testing.T) {
		cb := NewCircuitBreaker(-1, 1*time.Second)
		// Should open immediately on any failure
		cb.RecordFailure()
		assert.True(t, cb.IsOpen())
	})

	t.Run("Zero timeout", func(t *testing.T) {
		cb := NewCircuitBreaker(1, 0)
		cb.RecordFailure()
		// With zero timeout, circuit should never be open
		// (time.Since(cb.lastFailure) < 0 is always false)
		assert.False(t, cb.IsOpen())
	})

	t.Run("Negative timeout", func(t *testing.T) {
		cb := NewCircuitBreaker(1, -1*time.Second)
		cb.RecordFailure()
		// With negative timeout, circuit should never be open
		// (time.Since(cb.lastFailure) < negative is always false)
		assert.False(t, cb.IsOpen())
	})
}

func TestCircuitBreaker_GetFailures(t *testing.T) {
	cb := NewCircuitBreaker(5, 1*time.Second)

	// Test initial state
	assert.Equal(t, 0, cb.GetFailures())

	// Test after failures
	cb.RecordFailure()
	assert.Equal(t, 1, cb.GetFailures())

	cb.RecordFailure()
	assert.Equal(t, 2, cb.GetFailures())

	// Test after success
	cb.RecordSuccess()
	assert.Equal(t, 0, cb.GetFailures())
}

func TestCircuitBreaker_ThreadSafety(t *testing.T) {
	cb := NewCircuitBreaker(100, 1*time.Second)

	// Test concurrent reads and writes
	done := make(chan bool, 20)

	// 10 goroutines recording failures
	for i := 0; i < 10; i++ {
		go func() {
			cb.RecordFailure()
			done <- true
		}()
	}

	// 10 goroutines checking state
	for i := 0; i < 10; i++ {
		go func() {
			_ = cb.IsOpen()
			_ = cb.GetFailures()
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 20; i++ {
		<-done
	}

	// Should not panic and should have consistent state
	assert.Equal(t, 10, cb.GetFailures())
	assert.False(t, cb.IsOpen()) // Not at threshold yet
}

func TestCircuitBreaker_RealWorldScenario(t *testing.T) {
	// Simulate a real-world scenario with 5 failures threshold and 30s timeout
	cb := NewCircuitBreaker(5, 30*time.Second)

	// Simulate 5 consecutive failures to trigger circuit breaker
	for i := 0; i < 5; i++ {
		cb.RecordFailure()
		// Circuit should be closed for first 4 failures, open after 5th
		if i < 4 {
			assert.False(t, cb.IsOpen(), "Circuit should be closed after %d failures", i+1)
		} else {
			assert.True(t, cb.IsOpen(), "Circuit should be open after 5th failure")
		}
	}

	// 6th failure should keep circuit open
	cb.RecordFailure()
	assert.True(t, cb.IsOpen(), "Circuit should still be open after 6th failure")

	// Success should close the circuit
	cb.RecordSuccess()
	assert.False(t, cb.IsOpen(), "Circuit should be closed after success")

	// Final state should be closed with 0 failures
	assert.False(t, cb.IsOpen())
	assert.Equal(t, 0, cb.GetFailures())
}
