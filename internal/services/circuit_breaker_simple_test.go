package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCircuitBreaker_Simple(t *testing.T) {
	// Test basic circuit breaker functionality
	cb := NewCircuitBreaker(3, 100*time.Millisecond)

	// Initially closed
	assert.False(t, cb.IsOpen())
	assert.Equal(t, 0, cb.GetFailures())

	// Record some failures
	cb.RecordFailure()
	assert.False(t, cb.IsOpen())
	assert.Equal(t, 1, cb.GetFailures())

	cb.RecordFailure()
	assert.False(t, cb.IsOpen())
	assert.Equal(t, 2, cb.GetFailures())

	// Third failure should open circuit
	cb.RecordFailure()
	assert.True(t, cb.IsOpen())
	assert.Equal(t, 3, cb.GetFailures())

	// Wait for timeout
	time.Sleep(150 * time.Millisecond)
	assert.False(t, cb.IsOpen())

	// Record success should reset
	cb.RecordSuccess()
	assert.False(t, cb.IsOpen())
	assert.Equal(t, 0, cb.GetFailures())
}
