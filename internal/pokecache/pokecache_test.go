package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	c := NewCache(5 * time.Minute)

	key := "test-key"
	val := []byte("test-value")

	c.Add(key, val)

	got, ok := c.Get(key)
	if !ok {
		t.Errorf("expected key %q to exist", key)
	}

	if string(got) != string(val) {
		t.Errorf("expected %q, got %q", val, got)
	}

	_, ok = c.Get("nonexistent")
	if ok {
		t.Error("expected nonexistent key to return false")
	}
}

func TestReap(t *testing.T) {
	interval := 5 * time.Millisecond
	c := NewCache(interval)

	key := "reap-key"
	c.Add(key, []byte("reap-value"))

	_, ok := c.Get(key)
	if !ok {
		t.Error("expected key to exist before reaping")
	}

	time.Sleep(interval * 2)

	_, ok = c.Get(key)
	if ok {
		t.Error("expected key to be reaped after interval")
	}
}
