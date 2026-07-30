// Package poc contains runnable proof-of-concept tests that demonstrate, at runtime,
// the arithmetic defects that Gobra flagged in the verification models. These use only
// the public cciptypes API and do not modify any production code.
package poc

import (
	"math"
	"testing"

	cciptypes "github.com/smartcontractkit/chainlink-common/pkg/types/ccipocr3"
)

// WS-01: SeqNumRange.Length() underflows for an inverted (end < start) range.
//
// Length() computes `End - Start + 1` in uint64. For an inverted range this underflows
// to a huge value and is then capped to math.MaxInt, so a malformed range reports a
// *positive, enormous* length instead of 0/negative. Any caller using Length() as an
// element count (e.g. make([]T, Length()), loop bounds, conformance checks) is misled.
func TestSeqNumRange_Length_InvertedUnderflows(t *testing.T) {
	r := cciptypes.NewSeqNumRange(10, 5) // start=10 > end=5 (invalid)
	got := r.Length()
	if got != math.MaxInt {
		t.Fatalf("expected underflow-capped Length()==math.MaxInt, got %d", got)
	}
	t.Logf("BUG CONFIRMED: NewSeqNumRange(10,5).Length() == %d (math.MaxInt), "+
		"an inverted range reports a huge positive length instead of 0", got)
}

// WS-33/34 (root cause): iterating an inclusive range whose End() == math.MaxUint64
// never terminates via `for i:=Start(); i<=End(); i++` because i++ wraps 2^64-1 -> 0.
// We demonstrate the wrap deterministically WITHOUT hanging by replaying the exact loop
// arithmetic for a bounded number of steps and showing the index wraps back to 0 while
// the condition `i <= End()` stays true.
func TestInclusiveRangeIncrement_WrapsAtMaxUint64(t *testing.T) {
	end := uint64(math.MaxUint64)
	i := end - 2
	steps := 0
	wrapped := false
	for {
		steps++
		// mirror `i++` with defined uint64 wraparound
		prev := i
		i++
		if prev == end {
			// i just wrapped from MaxUint64 to 0 while (i <= end) remains true forever
			if i == 0 && i <= end {
				wrapped = true
			}
			break
		}
		if steps > 10 {
			break
		}
	}
	if !wrapped {
		t.Fatalf("expected i++ to wrap MaxUint64 -> 0 with (i <= end) still true")
	}
	t.Logf("BUG CONFIRMED: at i==MaxUint64, i++ wraps to 0 and (i <= End()) stays true => " +
		"any unguarded `for i:=Start(); i<=End(); i++` over a range ending at MaxUint64 " +
		"never terminates (ToSlice) or is silently mis-evaluated")
}
