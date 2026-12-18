// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"hash/fnv"
	"strconv"
	"strings"
	"testing"

	cron "github.com/netresearch/go-cron"
)

// TestHashValuesMatchParser verifies that hashValues gives the values the
// parser picks for an H item of the minutes or the hours, under many keys:
// steps within their range, wrapped and over the whole field, a step past the
// size of its range, and single values.
func TestHashValuesMatchParser(t *testing.T) {
	t.Parallel()
	whole := func(field string, step int) hashItem {
		return hashItem{field: field, hi: fieldMost(field), step: step, whole: true}
	}
	ranged := func(field string, lo, hi, step int) hashItem {
		return hashItem{field: field, lo: lo, hi: hi, step: step}
	}
	for _, tt := range []struct {
		spec string
		h    hashItem
	}{
		{"H(50-10)/15 * * * *", ranged(unitMinute, 50, 10, 15)},
		{"H/40 * * * *", whole(unitMinute, 40)},
		{"H(1-0)/2 * * * *", ranged(unitMinute, 1, 0, 2)},
		{"H(0-29)/10 * * * *", ranged(unitMinute, 0, 29, 10)},
		{"H/7 * * * *", whole(unitMinute, 7)},
		{"H(0-9)/40 * * * *", ranged(unitMinute, 0, 9, 40)},
		{"H * * * *", whole(unitMinute, 0)},
		{"H(0-29) * * * *", ranged(unitMinute, 0, 29, 0)},
		{"H(50-10) * * * *", ranged(unitMinute, 50, 10, 0)},
		{"0 H/5 * * *", whole(unitHour, 5)},
		{"0 H(9-17) * * *", ranged(unitHour, 9, 17, 0)},
	} {
		fields := strings.Fields(tt.spec) // the item leads, or follows minute 0
		if c := tt.h.cron(); c != fields[0] && c != fields[1] {
			t.Fatalf("%q: the item is %q", tt.spec, c)
		}
		for i := range 500 {
			key := "k" + strconv.Itoa(i)
			want := parsedBits(t, tt.spec, key, tt.h.field)
			f := fnv.New64a()
			_, _ = f.Write([]byte(key))
			var got uint64
			for _, v := range hashValues(tt.h, fieldMost(tt.h.field), f.Sum64()) {
				got |= 1 << v
			}
			if got != want {
				t.Errorf("%q under %q: hashValues gives %b, the parser %b", tt.spec, key, got, want)
				break
			}
		}
	}
}

// parsedBits returns the bits of field, the minutes or the hours, that the
// parser gives spec under key.
func parsedBits(t *testing.T, spec, key, field string) uint64 {
	t.Helper()
	sched, err := cron.FullParser().WithHashKey(key).Parse(spec)
	if err != nil {
		t.Fatalf("parse %q: %v", spec, err)
	}
	s, ok := sched.(*cron.SpecSchedule)
	if !ok {
		t.Fatalf("parse %q: %T", spec, sched)
	}
	if field == unitHour {
		return s.Hour & (1<<24 - 1)
	}
	return s.Minute & (1<<60 - 1)
}
