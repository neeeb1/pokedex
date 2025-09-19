package pokecache

import (
	"fmt"
	"testing"
	"time"
)

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond
	cache := NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))

	_, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key")
		return
	}

	time.Sleep(waitTime)

	_, ok = cache.Get("https://example.com")
	if ok {
		t.Errorf("expected key to have been culled")
		return
	}
}

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second

	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "http://example.com",
			val: []byte("test"),
		},
		{
			key: "http://example.com/example/path",
			val: []byte("anothertest"),
		},
		{
			key: "http://example.com/we/out/here",
			val: []byte("testingupastorm"),
		},
	}

	for i, c := range cases {
		t.Run(fmt.Sprintf("Test case %v", i), func(t *testing.T) {
			cache := NewCache(interval)
			cache.Add(c.key, c.val)
			val, ok := cache.Get(c.key)
			if !ok {
				t.Errorf("expected to find key, but didn't")
				return
			}
			if string(val) != string(c.val) {
				t.Errorf("expected to find value, but didn't")
				return
			}
		})
	}
}
