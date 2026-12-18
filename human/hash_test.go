// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"errors"
	"slices"
	"testing"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

// TestFixedTimes verifies fixed seconds, minutes and hours, which the hash key
// picks, and the clause that names them.
func TestFixedTimes(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser().WithHashKey("job"), []specTest{
		{"at a fixed minute past the hour; the hash key fixes the minute", "H * * * *"},
		{"at a fixed minute past the hour", "H * * * *"},
		{"at a fixed minute between minutes 0 and 29 past the hour; the hash key fixes the minute", "H(0-29) * * * *"},
		{"at a fixed minute past the hour, either between minutes 0 and 10 or between minutes 50 and 59; the hash key fixes the minute", "H(50-10) * * * *"},
		{"at a fixed minute past the hour, either minute 0 or between minutes 50 and 59; the hash key fixes the minute", "H(50-0) * * * *"},
		{"at a fixed minute past the hour, either between minutes 0 and 5 or minute 59; the hash key fixes the minute", "H(59-5) * * * *"},
		{"at a fixed minute during the 9 am hour every day, either minute 0 or between minutes 50 and 59; the hash key fixes the minute", "H(50-0) 9 * * *"},
		{"at a fixed minute during the 9 am hour every day; the hash key fixes the minute", "H 9 * * *"},
		{"at a fixed minute past every hour from midnight thru 5 am and the 11 pm hour every day; the hash key fixes the minute", "H 23-5 * * *"},
		{"at a fixed minute every 2 hours starting with the midnight hour in every day; the hash key fixes the minute", "H */2 * * *"},
		{"at the top of a fixed hour between the hours of 9 am and 5 pm every day; the hash key fixes the hour", "0 H(9-17) * * *"},
		{"at minutes 0 and 30 at a fixed hour every day; the hash key fixes the hour", "0,30 H * * *"},
		{"every minute during a fixed hour; the hash key fixes the hour", "* H * * *"},
		{"at a fixed minute at a fixed hour every day; the hash key fixes the minute and the hour", "H H * * *"},
		{"at a fixed second within a minute; the hash key fixes the second", "H * * * * *"},
		{"at a fixed second within minutes 0 and 30 in every hour; the hash key fixes the second", "H 0,30 * * * *"},
		{"at a fixed second at 9:30 am and 5:30 pm every day; the hash key fixes the second", "H 30 9,17 * * *"},
		{"at a fixed second and a fixed minute during the 9 am hour every day; the hash key fixes the second and the minute", "H H 9 * * *"},
		{"at a fixed second at the top of a fixed hour every day; the hash key fixes the second and the hour", "H 0 H * * *"},
		// a late "either" in front of a clause on short months
		{"at a fixed minute past the hour on the 30th of the month, either minute 0 or between minutes 50 and 59; " +
			"the 30th runs only in months that have one; the hash key fixes the minute", "H(50-0) * 30 * *"},
		// a fixed second over a range of hours, which ends in its last minute
		{"at a fixed second within every minute from 9 am thru 5:59 pm every day; the hash key fixes the second", "H * 9-17 * * *"},
		// a late "either" goes to the fixed value its unit names
		{"at a fixed minute at a fixed hour every day, either minute 0 or between minutes 50 and 59", "H(50-0) H * * *"},
		// the hash key clause names its units in any order
		{"at a fixed minute at a fixed hour every day; the hash key fixes the hour and the minute", "H H * * *"},
		// "at minute N" in front of a fixed hour (H16)
		{"at minute 30 at a fixed hour every day; the hash key fixes the hour", "30 H * * *"},
		// a range of the whole field is plain H
		{"at a fixed minute between minutes 0 and 59 past the hour", "H * * * *"},
		// "either" right behind its value, closed by a comma
		{"at a fixed second, either second 0 or between seconds 50 and 59, within a fixed minute in every hour; " +
			"the hash key fixes the second and the minute", "H(50-0) H * * * *"},
	})
}

// TestFixedErrors verifies the errors for fixed values and the clauses about
// them.
func TestFixedErrors(t *testing.T) {
	t.Parallel()
	checkErrors(t, cron.FullParser().WithHashKey("job"), []errorTest{
		{"at a fixed minute past the hour; the hash key fixes the hour", human.ErrNoteMismatch, "the hash key fixes the hour"},
		{"at a fixed minute at a fixed hour every day; the hash key fixes the minute", human.ErrNoteMismatch, "the hash key fixes the minute"},
		{"at 9 am, either minute 0 or between minutes 50 and 59", human.ErrMisplacedWord, "either"},
		{"at a fixed minute between minutes 0 and 60 past the hour", cron.ErrOutOfRange, "60"},
		{"at a fixed minute and a fixed minute past the hour", human.ErrMisplacedWord, "and"},
		// a unit named twice, and one with no fixed value
		{
			"at a fixed minute past the hour; the hash key fixes the minute and the minute", human.ErrNoteMismatch,
			"the hash key fixes the minute and the minute",
		},
		{"at a fixed minute past the hour; the hash key fixes both minutes", human.ErrNoteMismatch, "the hash key fixes both minutes"},
		{"at 9 am; the hash key fixes the minute", human.ErrNoteMismatch, "the hash key fixes the minute"},
		// the clause comes last
		{"at a fixed minute past the hour; the hash key fixes the minute every day", human.ErrMisplacedWord, "every"},
		// a late "either" with no fixed value of its unit, or with another unit
		{"at a fixed minute past the hour, either second 0 or between seconds 50 and 59", human.ErrMisplacedWord, "either"},
		{"at a fixed minute past the hour, either minute 0 or between seconds 50 and 59", human.ErrMisplacedWord, "seconds"},
		{
			"at a fixed minute between minutes 0 and 29 past the hour, either minute 0 or between minutes 50 and 59",
			human.ErrMisplacedWord, "either",
		},
		// the two parts of "either" are the two ends of the hour
		{
			"at a fixed minute past the hour, either minute 5 or between minutes 50 and 59", human.ErrNoCronForm,
			"either minute 5 or between minutes 50 and 59",
		},
		{
			"at a fixed minute past the hour, either minute 0 or between minutes 50 and 58", human.ErrNoCronForm,
			"either minute 0 or between minutes 50 and 58",
		},
		{
			"at a fixed minute past the hour, either between minutes 0 and 50 or between minutes 40 and 59", human.ErrNoCronForm,
			"either between minutes 0 and 50 or between minutes 40 and 59",
		},
		// clocks after a fixed second share one minute and name no seconds
		{"at a fixed second at 9 am and 9:30 am every day", human.ErrNoCronForm, "9 am and 9:30 am"},
		{"at a fixed second at 9:00:05 am every day", human.ErrNoCronForm, "9:00:05 am"},
		{"at a fixed second at 9:00 and 5 pm every day", human.ErrTimeInvalid, "9:00"},
		// a fixed value of another unit
		{"at the top of a fixed minute", human.ErrMisplacedWord, "minute"},
		{"at a fixed second and a fixed hour every day", human.ErrMisplacedWord, "and"},
	})
}

// TestMinuteBeforeFixedHourOnly verifies that "at minute N" reads only in front
// of a fixed hour (H16). Elsewhere it is the error it was before the fixed
// values, at the same words.
func TestMinuteBeforeFixedHourOnly(t *testing.T) {
	t.Parallel()
	h := human.New(cron.FullParser().WithHashKey("job"))
	for _, tt := range []struct {
		text, got string
		offset    int // in the text without its mark
	}{
		{"at minute 30", "minute", 3},
		{"at minute 30 past the hour", "minute", 3},
		{"at minute 30 every day", "minute", 3},
		{"at minute 30 in every hour", "minute", 3},
		{"at minute 30 during the 9 am hour", "minute", 3},
		{"at minute 30 at 9 am", "minute", 3},
		{"at minute 30 at a fixed second", "minute", 3},
		{"at minute 30 at a fixed minute", "minute", 3},
		{"every minute, at minute 30", "minute", 17},
		{"at 9 am and at minute 30 past every hour from 6 pm thru 11 pm", "minute", 15},
		{"from 9 am thru 5 pm, at minute 30 past each hour", "at", 21},
	} {
		text := en(tt.text)
		sched, err := h.Parse(text)
		if sched != nil || !errors.Is(err, human.ErrMisplacedWord) {
			t.Errorf("Parse(%q) = %v, %v, want the kind %s", text, sched, err, human.ErrMisplacedWord)
			continue
		}
		if e := parseError(t, text, err); e.Got != tt.got || e.Offset != len(en(""))+tt.offset {
			t.Errorf("%q: got %q at %d, want %q at %d", text, e.Got, e.Offset, tt.got, len(en(""))+tt.offset)
		}
	}
}

// TestFixedNeedsKey verifies that a fixed value needs a parser with a hash key
// and the Hash option, and that the errors point at its words.
func TestFixedNeedsKey(t *testing.T) {
	t.Parallel()
	text := en("at a fixed minute past the hour; the hash key fixes the minute")
	_, err := human.New(cron.FullParser()).Parse(text)
	if e := parseError(t, text, err); e.Kind != cron.ErrHashKeyRequired || e.Got != "a fixed minute" {
		t.Errorf("Parse without a hash key: %v, want %s at %q", err, cron.ErrHashKeyRequired, "a fixed minute")
	}
	noHash := cron.MustNewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow).WithHashKey("job")
	_, err = human.New(noHash).Parse(text)
	if e := parseError(t, text, err); e.Kind != cron.ErrOptionRequired || e.Got != "a fixed minute" ||
		!slices.Equal(e.Options, []string{"Hash"}) {
		t.Errorf("Parse without Hash: %v, want %s with the option Hash at %q", err, cron.ErrOptionRequired, "a fixed minute")
	}
	named, err := human.New(cron.FullParser()).ParseNamed(text, "job")
	if err != nil {
		t.Fatalf("ParseNamed: %v", err)
	}
	keyed, err := human.New(cron.FullParser().WithHashKey("job")).Parse(text)
	if err != nil {
		t.Fatalf("Parse with a hash key: %v", err)
	}
	if !sameSchedule(named, keyed) {
		t.Errorf("ParseNamed(%q, \"job\") differs from Parse with the hash key \"job\"", text)
	}
}

// TestCronNamedFixed verifies that a Cron gives a job's name to the parser as
// the hash key of a text with a fixed value, whose words don't start with H, as
// it does for H in a cron spec.
func TestCronNamedFixed(t *testing.T) {
	t.Parallel()
	text := en("at a fixed minute during the 2 am hour every day")
	c := cron.New(cron.WithParser(human.New(cron.FullParser())))
	spec := cron.New(cron.WithParser(cron.FullParser()))
	var scheds []cron.Schedule
	for _, name := range []string{"job-a", "job-b"} {
		id, err := c.AddFunc(text, func() {}, cron.WithName(name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		want, err := spec.AddFunc("H 2 * * *", func() {}, cron.WithName(name))
		if err != nil {
			t.Fatal(err)
		}
		if !sameSchedule(c.Entry(id).Schedule, spec.Entry(want).Schedule) {
			t.Errorf("%s: the schedule differs from that of H 2 * * *", name)
		}
		scheds = append(scheds, c.Entry(id).Schedule)
	}
	if sameSchedule(scheds[0], scheds[1]) {
		t.Error("job-a and job-b run at the same minute")
	}
	if err := c.ValidateSpec(text); err != nil {
		t.Errorf("ValidateSpec: %v", err)
	}
	if _, err := c.AddFunc(text, func() {}); !errors.Is(err, cron.ErrHashKeyRequired) {
		t.Errorf("unnamed job: %v, want %s", err, cron.ErrHashKeyRequired)
	}
}

// TestCronNamedPlain verifies that a text with no fixed value reads the same in
// a named job, which the Cron parses with ParseNamed, as with Parse.
func TestCronNamedPlain(t *testing.T) {
	t.Parallel()
	h := human.New(cron.FullParser())
	c := cron.New(cron.WithParser(h))
	for _, text := range []string{en("weekdays at 6pm"), en("at 9:30 am on the 1st of the month"), "0 9 * * *"} {
		id, err := c.AddFunc(text, func() {}, cron.WithName(text))
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		want, err := h.Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		if !sameSchedule(c.Entry(id).Schedule, want) {
			t.Errorf("%q: a named job reads otherwise than Parse", text)
		}
	}
}

// TestFixedKeyErrorWords verifies that the error for a missing hash key points
// at the first fixed value in the order of the fields, also after a late
// "either" has given it a range.
func TestFixedKeyErrorWords(t *testing.T) {
	t.Parallel()
	checkErrors(t, cron.FullParser(), []errorTest{
		{"at a fixed minute past the hour, either minute 0 or between minutes 50 and 59", cron.ErrHashKeyRequired, "a fixed minute"},
		{"at a fixed minute at a fixed hour every day, either minute 0 or between minutes 50 and 59", cron.ErrHashKeyRequired, "a fixed minute"},
		{"at a fixed second at the top of a fixed hour every day", cron.ErrHashKeyRequired, "a fixed second"},
		{"every minute during a fixed hour between the hours of 9 am and 5 pm", cron.ErrHashKeyRequired, "a fixed hour"},
	})
}

// TestFixedBesideFullLists verifies a fixed value beside a list of every hour
// of the day, or of the values 0 thru 23 in another field, which have no gap
// to wrap at, and beside minutes that end at 23, which never wrap.
func TestFixedBesideFullLists(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser().WithHashKey("job"), []specTest{
		{"at a fixed minute past every hour from midnight thru 11 pm", "H 0-23 * * *"},
		{"at a fixed minute past the midnight hour and every hour from 1 am thru 11 pm", "H 0-23 * * *"},
		{"at a fixed minute during the hours of midnight, 1 am, 2 am, 3 am, 4 am, 5 am, 6 am, 7 am, 8 am, 9 am, 10 am, " +
			"11 am, noon, 1 pm, 2 pm, 3 pm, 4 pm, 5 pm, 6 pm, 7 pm, 8 pm, 9 pm, 10 pm, and 11 pm", "H 0-23 * * *"},
		{"at a fixed second within every minute from midnight thru 11:59 pm", "H * 0-23 * * *"},
		{"at a fixed second within minutes 0 thru 23 in every hour", "H 0-23 * * * *"},
		{"at seconds 0 thru 23 within a fixed minute", "0-23 H * * * *"},
		{"at a fixed second within minutes 0 thru 5 and 20 thru 23 in every hour", "H 0-5,20-23 * * * *"},
	})
}

// sameSchedule reports whether a and b are spec schedules with the same
// fields.
func sameSchedule(a, b cron.Schedule) bool {
	x, ok := a.(*cron.SpecSchedule)
	y, ok2 := b.(*cron.SpecSchedule)
	return ok && ok2 && x.Second == y.Second && x.Minute == y.Minute && x.Hour == y.Hour &&
		x.Dom == y.Dom && x.Month == y.Month && x.Dow == y.Dow
}
