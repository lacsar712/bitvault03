package slots

import "testing"

// TestSlotBagNewIsUsable is a regression guard for a nil-map panic: NewSlotBag
// previously returned &SlotBag{} without initializing the counters map, so the
// first Set panicked with "assignment to entry in nil map".
//
// Keep this independent from runtime_test.go so the guard survives even if the
// original test is edited or removed.
func TestSlotBagNewIsUsable(t *testing.T) {
	t.Run("set immediately after new does not panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("NewSlotBag().Set panicked: %v", r)
			}
		}()
		bag := NewSlotBag()
		bag.Set("a", 12)
	})

	t.Run("set then get round-trips", func(t *testing.T) {
		bag := NewSlotBag()
		bag.Set("a", 12)
		if got := bag.Get("a"); got != 12 {
			t.Fatalf("got %d, want 12", got)
		}
	})

	t.Run("multiple slots are independent", func(t *testing.T) {
		bag := NewSlotBag()
		bag.Set("a", 1)
		bag.Set("b", 2)
		bag.Set("a", 3) // overwrite
		if got := bag.Get("a"); got != 3 {
			t.Fatalf("slot a: got %d, want 3 (overwrite)", got)
		}
		if got := bag.Get("b"); got != 2 {
			t.Fatalf("slot b: got %d, want 2", got)
		}
	})

	t.Run("missing slot reads as zero", func(t *testing.T) {
		if got := NewSlotBag().Get("nope"); got != 0 {
			t.Fatalf("got %d, want 0 for absent slot", got)
		}
	})
}
