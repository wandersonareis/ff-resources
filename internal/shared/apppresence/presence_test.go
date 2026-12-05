package apppresence

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestAcquireAndRelease(t *testing.T) {
	id := fmt.Sprintf("test.%d", time.Now().UnixNano())
	t.Cleanup(func() { cleanup(id) })

	if IsRunning(id) {
		t.Fatal("presença não deveria existir antes do Acquire")
	}

	guard, err := Acquire(id)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if !IsRunning(id) {
		t.Fatal("presença deveria existir depois do Acquire")
	}

	if _, err := Acquire(id); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("segundo Acquire = %v, esperava ErrAlreadyRunning", err)
	}

	if err := guard.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if IsRunning(id) {
		t.Fatal("presença deveria sumir depois do Close")
	}
}
