package webgpu

import "testing"

// received reads what a call got, without waiting.
func received(results <-chan int) (int, bool) {
	select {
	case result := <-results:
		return result, true
	default:
		return 0, false
	}
}

func TestRegistry(t *testing.T) {
	tests := []struct {
		name        string
		run         func(t *testing.T, calls *registry[int])
		wantDropped uint64
	}{
		{"a call completes once", func(t *testing.T, calls *registry[int]) {
			id, results := calls.add()
			calls.fire(id, 7)
			if got, ok := received(results); !ok || got != 7 {
				t.Errorf("result = %d, %v; want 7", got, ok)
			}
		}, 0},
		{"a second firing is dropped", func(t *testing.T, calls *registry[int]) {
			id, results := calls.add()
			calls.fire(id, 7)
			calls.fire(id, 8)
			if got, ok := received(results); !ok || got != 7 {
				t.Errorf("result = %d, %v; want the first, 7", got, ok)
			}
			if got, ok := received(results); ok {
				t.Errorf("a second result %d arrived", got)
			}
		}, 1},
		{"an unknown id is dropped", func(t *testing.T, calls *registry[int]) {
			calls.fire(12345, 7)
		}, 1},
		{"an abandoned call that fires later is dropped", func(t *testing.T, calls *registry[int]) {
			id, results := calls.add()
			calls.abandon(id)
			calls.fire(id, 7)
			if got, ok := received(results); ok {
				t.Errorf("an abandoned call got %d", got)
			}
		}, 1},
		{"ids never repeat and are never zero", func(t *testing.T, calls *registry[int]) {
			seen := map[uint64]bool{0: true}
			for i := range 100 {
				id, _ := calls.add()
				if seen[id] {
					t.Fatalf("id %d repeats", id)
				}
				seen[id] = true
				if i%2 == 0 {
					calls.fire(id, i)
				} else {
					calls.abandon(id)
				}
			}
		}, 0},
		// A callback runs inside a C call, often on the goroutine that reads
		// the result afterwards: a send that waits for a reader would hang.
		{"firing never waits for a reader", func(t *testing.T, calls *registry[int]) {
			id, results := calls.add()
			calls.fire(id, 7)
			calls.fire(id, 8)
			if len(results) != 1 {
				t.Errorf("%d results are buffered, want 1", len(results))
			}
		}, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			calls := &registry[int]{}
			test.run(t, calls)
			if got := calls.droppedCount(); got != test.wantDropped {
				t.Errorf("dropped %d firings, want %d", got, test.wantDropped)
			}
		})
	}
}
