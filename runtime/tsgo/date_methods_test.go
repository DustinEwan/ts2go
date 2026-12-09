package tsgo_test

import (
	"strings"
	"testing"
	"time"

	"github.com/DustinEwan/ts2go/runtime/tsgo"
)

// TestDateSetDateMutatesClock verifies that setDate mutates the shared clock
// and returns the updated epoch milliseconds, matching ECMAScript semantics.
func TestDateSetDateMutatesClock(t *testing.T) {
	d := tsgo.NewDate(tsgo.Number(0))
	before := tsgo.Num(tsgo.CallMethod(d, "getTime"))
	ret := tsgo.CallMethod(d, "setDate", tsgo.Number(15))
	after := tsgo.Num(tsgo.CallMethod(d, "getTime"))
	if after == before {
		t.Fatalf("setDate did not mutate the clock: before=%v after=%v", before, after)
	}
	if ret.Kind() != tsgo.KindNumber {
		t.Fatalf("setDate must return the new timestamp as a number, got %v", ret.Kind())
	}
	if tsgo.Num(ret) != after {
		t.Fatalf("setDate return (%v) must equal the updated getTime (%v)", tsgo.Num(ret), after)
	}
}

// TestDateSetDateLoop reproduces the pi-insights idiom
// for (let d = new Date(a); d <= b; d.setDate(d.getDate() + 1)): each setDate
// must be observed by the next relational comparison, so the loop terminates.
func TestDateSetDateLoop(t *testing.T) {
	jan1 := float64(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli())
	jan4 := float64(time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC).UnixMilli())
	end := tsgo.NewDate(tsgo.Number(jan4))
	d := tsgo.NewDate(tsgo.Number(jan1))
	iterations := 0
	for tsgo.LessEqual(d, end) && iterations < 100 {
		day := tsgo.CallMethod(d, "getDate")
		tsgo.CallMethod(d, "setDate", tsgo.Number(tsgo.Num(day)+1))
		iterations++
	}
	if iterations < 2 {
		t.Fatalf("date loop should iterate at least twice, got %d", iterations)
	}
	if iterations >= 100 {
		t.Fatalf("date loop failed to terminate (setDate not observed): %d", iterations)
	}
}

// TestDateSetHoursZero mirrors today.setHours(0, 0, 0, 0): after zeroing the
// local time the getters must report zero regardless of the host timezone.
func TestDateSetHoursZero(t *testing.T) {
	millis := float64(time.Date(2024, 3, 10, 13, 45, 30, 500, time.UTC).UnixMilli())
	d := tsgo.NewDate(tsgo.Number(millis))
	before := tsgo.Num(tsgo.CallMethod(d, "getTime"))
	tsgo.CallMethod(d, "setHours", tsgo.Number(0), tsgo.Number(0), tsgo.Number(0), tsgo.Number(0))
	if after := tsgo.Num(tsgo.CallMethod(d, "getTime")); after == before {
		t.Fatalf("setHours did not mutate the clock")
	}
	for name, want := range map[string]float64{
		"getHours":        0,
		"getMinutes":      0,
		"getSeconds":      0,
		"getMilliseconds": 0,
	} {
		if got := tsgo.Num(tsgo.CallMethod(d, name)); got != want {
			t.Errorf("after setHours(0,0,0,0): %s = %v, want %v", name, got, want)
		}
	}
}

// TestDateToTimeStringShape checks the "HH:MM:SS GMT±HHMM" shape whose first
// eight characters are the 24-hour time, which pi-insights slices to 0..8.
func TestDateToTimeStringShape(t *testing.T) {
	d := tsgo.NewDate(tsgo.Number(0))
	v := tsgo.CallMethod(d, "toTimeString")
	if v.Kind() != tsgo.KindString {
		t.Fatalf("toTimeString must return a string, got %v", v.Kind())
	}
	s := v.GoString()
	if len(s) < 8 || s[2] != ':' || s[5] != ':' {
		t.Fatalf("toTimeString must start with HH:MM:SS, got %q", s)
	}
	if !strings.Contains(s, "GMT") {
		t.Fatalf("toTimeString must include a GMT offset, got %q", s)
	}
}

// TestDateSetTimeMutates verifies setTime replaces the clock outright.
func TestDateSetTimeMutates(t *testing.T) {
	d := tsgo.NewDate(tsgo.Number(0))
	ret := tsgo.CallMethod(d, "setTime", tsgo.Number(1700000000000))
	if got := tsgo.Num(tsgo.CallMethod(d, "getTime")); got != 1700000000000 {
		t.Fatalf("setTime did not update the clock: %v", got)
	}
	if tsgo.Num(ret) != 1700000000000 {
		t.Fatalf("setTime must return the new timestamp, got %v", tsgo.Num(ret))
	}
}
