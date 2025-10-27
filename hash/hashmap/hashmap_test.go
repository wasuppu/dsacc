package hashmap

import (
	"fmt"
	"testing"
)

func TestDoubleHash(t *testing.T) {
	h := New[int]()

	for i := range 5000 {
		key := fmt.Sprintf("key %d", i)
		h.Insert(key, i)
	}
	for i := 1000; i < 2000; i++ {
		key := fmt.Sprintf("key %d", i)
		h.Delete(key)
	}
	for i := 1500; i < 1600; i++ {
		key := fmt.Sprintf("key %d", i)
		h.Insert(key, i)
	}
	for i := 6000; i < 7000; i++ {
		key := fmt.Sprintf("key %d", i)
		h.Insert(key, i)
	}

	for i := range 1000 {
		key := fmt.Sprintf("key %d", i)
		if v, _ := h.Find(key); v != i {
			t.Fatalf("expected: %d, got: %d", i, v)
		}
	}
	for i := 1000; i < 1500; i++ {
		key := "no such key"
		if v, ok := h.Find(key); ok {
			t.Fatalf("expected not to found, got: %d", v)
		}
	}
	for i := 1500; i < 1600; i++ {
		key := fmt.Sprintf("key %d", i)
		if v, _ := h.Find(key); v != i {
			t.Fatalf("expected: %d, got: %d", i, v)
		}
	}
	for i := 1600; i < 2000; i++ {
		key := "no such key"
		if v, ok := h.Find(key); ok {
			t.Fatalf("expected not to found, got: %d", v)
		}
	}
	for i := 2000; i < 5000; i++ {
		key := fmt.Sprintf("key %d", i)
		if v, _ := h.Find(key); v != i {
			t.Fatalf("expected: %d, got: %d", i, v)
		}
	}
	for i := 5000; i < 6000; i++ {
		key := "no such key"
		if v, ok := h.Find(key); ok {
			t.Fatalf("expected not to found, got: %d", v)
		}
	}
	for i := 6000; i < 7000; i++ {
		key := fmt.Sprintf("key %d", i)
		h.Insert(key, i)
	}

	key := "no such key"
	if v, ok := h.Find(key); ok {
		t.Fatalf("expected not to found, got: %d", v)
	}
	fmt.Println("OK")
}
