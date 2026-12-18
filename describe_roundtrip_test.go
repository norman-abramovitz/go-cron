// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT

package cron_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

// roundTripExempt names the goldens whose description does not read back yet,
// by description, with the reason. A golden on it that reads back fails the
// test, so the list cannot go stale. Its description may read as a spec with
// another description, but not as one with the same description and other
// runs.
var roundTripExempt = map[string]string{
	// never runs
	"never runs": "never runs",
	// literal
	"minute 0, hour 0, day of month *, month H/3,2, day of week *":                                                                                                     "literal",
	"minute 0, hour 0, day of month 1, month *, day of week H/2":                                                                                                       "literal",
	"minute 0, hour 0, day of month 1,15,H, month *, day of week *":                                                                                                    "literal",
	"minute 0, hour 0, day of month 1,H/10, month *, day of week *":                                                                                                    "literal",
	"minute 0, hour 0, day of month H(31-1), month *, day of week *":                                                                                                   "literal",
	"minute 0, hour 0, day of month H(31-1)/2, month *, day of week *":                                                                                                 "literal",
	"minute 0, hour 0, day of month H, month *, day of week 0-6":                                                                                                       "literal",
	"minute 0, hour 0, day of month H,H(1-15), month *, day of week *":                                                                                                 "literal",
	"minute 0, hour 0, day of month H/10, month *, day of week 1":                                                                                                      "literal",
	"minute 0, hour 0, day of month H/10, month *, day of week 1, Berlin time, 1 hour ahead of UTC, 2 hours from March to October":                                     "literal",
	"minute 0, hour 0, day of month H/10, month *, day of week 1, Berlin time, 1 hour ahead of UTC, 2 hours from March to October, and 6 hours ahead of New York time": "literal",
	"minute 0, hour 0, day of month L,H, month *, day of week *":                                                                                                       "literal",
	"minute 0, hour H(20-5), day of month *, month *, day of week *":                                                                                                   "literal",
	"minute 0, hour H(9-17)/2, day of month *, month *, day of week *":                                                                                                 "literal",
	"minute 0, hour H/6,9, day of month *, month *, day of week *":                                                                                                     "literal",
	"minute 0,H, hour 9, day of month *, month *, day of week *":                                                                                                       "literal",
	"minute 30, hour 9,H, day of month *, month *, day of week *":                                                                                                      "literal",
	"minute 30, hour H(20-23),H(1-5), day of month *, month *, day of week *":                                                                                          "literal",
	"minute 30, hour H(20-23),H(1-5), day of month *, month *, day of week *, UTC":                                                                                     "literal",
	"minute 5,H, hour *, day of month *, month *, day of week *":                                                                                                       "literal",
	"minute H(0-29)/10, hour 9, day of month *, month *, day of week *":                                                                                                "literal",
	"minute H(59-0), hour *, day of month *, month *, day of week *":                                                                                                   "literal",
	"minute H(59-0), hour H/6, day of month *, month *, day of week *":                                                                                                 "literal",
	"minute H,5, hour H, day of month *, month *, day of week *":                                                                                                       "literal",
	"minute H/15,H/20, hour *, day of month *, month *, day of week *":                                                                                                 "literal",
	"minute H/15,H/20, hour *, day of month *, month *, day of week *, Berlin time, 1 hour ahead of UTC, 2 hours from March to October":                                "literal",
	"second 5, minute H, hour *, day of month *, month *, day of week *":                                                                                               "literal",
	"second H, minute 30, hour H, day of month *, month *, day of week *":                                                                                              "literal",
	"second H, minute 5-10, hour 9-17, day of month *, month *, day of week *":                                                                                         "literal",
	"second H, minute H/15, hour *, day of month *, month *, day of week *":                                                                                            "literal",
	"second H,5, minute 0, hour *, day of month *, month *, day of week *":                                                                                             "literal",
	"second H/15, minute *, hour */2, day of month *, month *, day of week *":                                                                                          "literal",
	// month step
	"at midnight on 3 days of the month, 10 days apart, starting from a fixed day in a fixed month between April and June; the hash key fixes the day and the month": "the step of a month decides the count",
	// zone
}

// sameRuns reports whether a and b run at the same times: the next 20 runs
// from the start of 2027 and from a leap day, or as many as there are.
func sameRuns(t *testing.T, a, b cron.Schedule) bool {
	t.Helper()
	return sameRunsFor(t, a, b, 20)
}

// sameRunsFor is sameRuns over the next n runs.
func sameRunsFor(t *testing.T, a, b cron.Schedule, n int) bool {
	t.Helper()
	for _, from := range []time.Time{
		time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2028, 2, 27, 0, 0, 0, 0, time.UTC),
	} {
		if !sameRunsFrom(a, b, from, n) {
			return false
		}
	}
	return true
}

// sameRunsFrom reports whether a and b have the same next n runs from one time,
// or as many as there are.
func sameRunsFrom(a, b cron.Schedule, from time.Time, n int) bool {
	x, y := from, from
	for range n {
		x, y = a.Next(x), b.Next(y)
		if !x.Equal(y) {
			return false
		}
		if x.IsZero() {
			break // both have ended
		}
	}
	return true
}

// severalSpecs names the goldens, by spec, whose description fits several
// specs that some hash keys run differently, with the reason. Such a golden
// reads as one of the others: it has to read and describe back, and has to
// run differently from its reading under some key of hashKeys, so the list
// cannot go stale.
var severalSpecs = map[string]string{
	"H/100 * * * *":      "a step past the end of the hour is one fixed minute, read as H",
	"H(1-0)/2 * * * *":   "a step over the whole hour from minute 1 is read as H/2, which starts from minute 0",
	"0 0 H/30 2 *":       "a step of 30 days leaves one day in February, which is described as a fixed day and read as H",
	"0 0 H/28 2 * 2027":  "a step of 28 days leaves one day in February 2027, which is described as a fixed day and read as H",
	"0 0 H/30 4 *":       "a step of 30 days leaves one day in April, which is described as a fixed day and read as H",
	"0 0 H(28-30)/2 2 *": "a step of 2 days over the 28th thru 30th leaves one day in February, which is described as a fixed day of the range and read without the step",
	"0 9 * * H(5-7)":     "a range of the week that ends on 7 is read as ending on 0, as \"Friday thru Sunday\" is 5-0",
	"0 9 * * H(0-6)":     "a range of the whole week is read as H",
	"0 9 * * H/7":        "a step of the whole week is one fixed day, read as H",
	"0 9 * * H(1-0)":     "a range of the whole week from Monday is read as H",
}

// hashKeys are the keys that a golden with H and its reading are compared
// under.
var hashKeys = func() []string {
	keys := make([]string, 64)
	for i := range keys {
		keys[i] = "k" + strconv.Itoa(i)
	}
	return keys
}()

// errOtherRuns and errOtherText are readsBack's errors for a description that
// reads as a schedule with other runs, or as a spec with another description.
var (
	errOtherRuns = errors.New("reads back with other runs")
	errOtherText = errors.New("reads back as a spec with another description")
)

// hasHash reports whether spec has an H item.
func hasHash(spec string) bool {
	fields := strings.Fields(spec)
	if len(fields) > 0 && strings.Contains(fields[0], "TZ=") {
		fields = fields[1:]
	}
	return strings.Contains(strings.Join(fields, " "), "H")
}

// readsBack returns nil if the golden's description reads as its spec does,
// or else the error that reading it gave, errOtherText or errOtherRuns. A
// spec with H is compared with the spec its description reads as under every
// key of hashKeys, and has to describe back.
func readsBack(t *testing.T, g cron.DescribeGolden) error {
	t.Helper()
	p := g.Parser.WithHashKey("describe")
	text := "@lang-en " + g.Want
	if !hasHash(g.Spec) {
		got, err := human.New(p).Parse(text)
		if err != nil {
			return err
		}
		if !runsAs(t, mustParse(t, p, g.Spec), got) {
			return errOtherRuns
		}
		return nil
	}
	spec, err := human.New(p).Spec(text)
	if err != nil {
		return err
	}
	if !describesBack(t, g, spec) {
		return errOtherText
	}
	for _, key := range hashKeys {
		keyed := g.Parser.WithHashKey(key)
		if !runsAs(t, mustParse(t, keyed, g.Spec), mustParse(t, keyed, spec)) {
			return errOtherRuns
		}
	}
	return nil
}

// mustParse returns the schedule of spec under p.
func mustParse(t *testing.T, p cron.Parser, spec string) cron.Schedule {
	t.Helper()
	sched, err := p.Parse(spec)
	if err != nil {
		t.Fatalf("parse %q: %v", spec, err)
	}
	return sched
}

// runsAs reports whether got, a reading, runs as want does. The next 20 runs
// of a dense schedule are all in its first minutes, so the times are
// compared as well. Two equal schedules run at the same times, so their runs
// are not walked: walking them for every hash key took over a minute with the
// race detector and coverage.
func runsAs(t *testing.T, want, got cron.Schedule) bool {
	t.Helper()
	return runsAsFor(t, want, got, 20)
}

// runsAsFor is runsAs over the next n runs.
func runsAsFor(t *testing.T, want, got cron.Schedule, n int) bool {
	t.Helper()
	if reflect.DeepEqual(want, got) {
		return true
	}
	wantBits, isSpec := timeBits(want)
	gotBits, ok := timeBits(got)
	return ok == isSpec && gotBits == wantBits && sameRunsFor(t, want, got, n)
}

// describesBack reports whether spec, a reading of the golden g, has its
// description under its parser, in the year the test has set for it.
func describesBack(t *testing.T, g cron.DescribeGolden, spec string) bool {
	t.Helper()
	desc, err := g.Parser.DescribeSpec(spec)
	return err == nil && desc == g.Want
}

func TestDescribeRoundTrip(t *testing.T) {
	for _, g := range cron.DescribeGoldenCases() {
		cron.SetDescribeYearForTest(t, g.Year)
		checkRoundTrip(t, g, readsBack(t, g))
	}
}

// checkRoundTrip reports a golden that reads back other than roundTripExempt
// and severalSpecs say, err being what readsBack returned for it.
func checkRoundTrip(t *testing.T, g cron.DescribeGolden, err error) {
	t.Helper()
	reason, exempt := roundTripExempt[g.Want]
	several, listed := severalSpecs[g.Spec]
	switch {
	case listed && err == nil:
		t.Errorf("%q (%s) runs as its reading under every key; remove it from severalSpecs (%s)", g.Want, g.Spec, several)
	case listed && !errors.Is(err, errOtherRuns):
		t.Errorf("%q (%s) is in severalSpecs (%s) and has to read and describe back: %v", g.Want, g.Spec, several, err)
	case listed, exempt && errors.Is(err, errOtherText):
	case errors.Is(err, errOtherRuns), errors.Is(err, errOtherText):
		t.Errorf("%q (%s) %v, a wrong reading", g.Want, g.Spec, err)
	case exempt && err == nil:
		t.Errorf("%q reads back; remove it from roundTripExempt (%s)", g.Want, reason)
	case !exempt && err != nil:
		t.Errorf("%q (%s) does not read back as its spec: %v", g.Want, g.Spec, err)
	}
}

// randomTimeItem returns one item of a field over 0 thru hi: a value, a
// range, a wrapped range or a step.
func randomTimeItem(r *rand.Rand, hi int) string {
	a, b := r.IntN(hi+1), r.IntN(hi+1)
	lo, top := min(a, b), max(a, b)
	switch k := r.IntN(6); {
	case k < 2:
		return strconv.Itoa(a)
	case k == 2:
		return fmt.Sprintf("%d-%d", lo, top)
	case k == 3:
		return fmt.Sprintf("%d-%d", top, lo)
	case k == 4:
		return fmt.Sprintf("*/%d", 2+r.IntN(hi/2))
	case top-lo < 2: // too short for a step
		return strconv.Itoa(a)
	default:
		return fmt.Sprintf("%d-%d/%d", lo, top, 2+r.IntN(min(6, top-lo-1)))
	}
}

// randomTimeField returns a field over 0 thru hi: *, one item, or a list of
// two or three items.
func randomTimeField(r *rand.Rand, hi int) string {
	n := r.IntN(4)
	if n == 0 {
		return "*"
	}
	if n == 1 {
		return randomTimeItem(r, hi)
	}
	items := make([]string, n)
	for i := range items {
		items[i] = randomTimeItem(r, hi)
	}
	return strings.Join(items, ",")
}

// timeBits is the second, minute and hour fields of a schedule as one value
// to compare, without the bit that marks a field written as *.
func timeBits(s cron.Schedule) ([3]uint64, bool) {
	spec, ok := s.(*cron.SpecSchedule)
	if !ok {
		return [3]uint64{}, false
	}
	const sixty, day = 1<<60 - 1, 1<<24 - 1
	return [3]uint64{spec.Second & sixty, spec.Minute & sixty, spec.Hour & day}, true
}

// readsBackTimes reports whether the description of spec, which p parses,
// reads back as a schedule with the same seconds, minutes and hours, or
// errSkipped for a description no reader takes.
func readsBackTimes(t *testing.T, p cron.Parser, spec string) (string, error) {
	t.Helper()
	want, err := p.Parse(spec)
	if err != nil {
		t.Fatalf("parse %q: %v", spec, err)
	}
	desc, err := p.DescribeSpec(spec)
	if err != nil {
		t.Fatalf("DescribeSpec(%q): %v", spec, err)
	}
	if desc == "never runs" || strings.HasPrefix(desc, "second ") {
		return desc, errSkipped
	}
	got, err := human.New(p).Parse("@lang-en " + desc)
	if err != nil {
		return desc, err
	}
	gotBits, ok := timeBits(got)
	wantBits, _ := timeBits(want)
	if !ok || gotBits != wantBits || !sameRuns(t, want, got) {
		return desc, errOtherRuns
	}
	return desc, nil
}

var errSkipped = errors.New("never runs or given field by field")

// TestDescribeRoundTripTimes reads back the descriptions of random specs over
// the second, minute and hour fields, with every day.
func TestDescribeRoundTripTimes(t *testing.T) {
	const n, seed = 2000, 299
	p := cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	r := rand.New(rand.NewPCG(seed, seed)) // fixed seed: the same specs on every run
	skipped := 0
	for range n {
		spec := randomTimeField(r, 59) + " " + randomTimeField(r, 59) + " " + randomTimeField(r, 23) + " * * *"
		desc, err := readsBackTimes(t, p, spec)
		switch {
		case errors.Is(err, errSkipped):
			skipped++
		case err != nil:
			t.Errorf("%q (%s) does not read back as its spec: %v", desc, spec, err)
		}
	}
	t.Logf("%d of %d random specs skipped (%.1f%%)", skipped, n, 100*float64(skipped)/n)
	if skipped*20 > n {
		t.Errorf("%d of %d random specs skipped, want at most 5%%", skipped, n)
	}
}

// randomDays returns a field of days: *, or a list of one to three items from
// item.
func randomDays(r *rand.Rand, item func(*rand.Rand) string) string {
	n := r.IntN(4)
	if n == 0 {
		return "*"
	}
	items := make([]string, n)
	for i := range items {
		items[i] = item(r)
	}
	return strings.Join(items, ",")
}

// randomDomItem returns one item of the day of the month.
func randomDomItem(r *rand.Rand) string {
	a, b := 1+r.IntN(31), 1+r.IntN(31)
	switch r.IntN(9) {
	case 0, 1:
		return strconv.Itoa(a)
	case 2:
		return fmt.Sprintf("%d-%d", min(a, b), max(a, b))
	case 3:
		return fmt.Sprintf("%d-%d", max(a, b), min(a, b))
	case 4:
		return fmt.Sprintf("*/%d", 2+r.IntN(14))
	case 5:
		return "L"
	case 6:
		return "LW"
	case 7:
		return fmt.Sprintf("L-%d", 1+r.IntN(30))
	default:
		return strconv.Itoa(a) + "W"
	}
}

// randomDowItem returns one item of the day of the week.
func randomDowItem(r *rand.Rand) string {
	a, b := r.IntN(7), r.IntN(7)
	switch r.IntN(8) {
	case 0, 1:
		return strconv.Itoa(a)
	case 2:
		return fmt.Sprintf("%d-%d", min(a, b), max(a, b))
	case 3:
		return fmt.Sprintf("%d-%d", max(a, b), min(a, b))
	case 4:
		return fmt.Sprintf("*/%d", 2+r.IntN(6)) // */7 is Sunday alone
	case 5:
		return fmt.Sprintf("%d#%d", a, 1+r.IntN(5))
	default:
		return strconv.Itoa(a) + "#L"
	}
}

// randomMonth returns a month field: *, a value, a range or a step.
func randomMonth(r *rand.Rand) string {
	a, b := 1+r.IntN(12), 1+r.IntN(12)
	switch r.IntN(5) {
	case 0, 1:
		return "*"
	case 2:
		return strconv.Itoa(a)
	case 3:
		return fmt.Sprintf("%d-%d", min(a, b), max(a, b))
	default:
		return fmt.Sprintf("*/%d", 2+r.IntN(5))
	}
}

// randomYear returns a year field: *, a year, a range or a step of more
// than six years.
func randomYear(r *rand.Rand) string {
	a, b := 2027+r.IntN(60), 2027+r.IntN(60)
	switch r.IntN(5) {
	case 0, 1:
		return "*"
	case 2:
		return strconv.Itoa(a)
	case 3:
		return fmt.Sprintf("%d-%d", min(a, b), max(a, b))
	default:
		return fmt.Sprintf("%d-2200/%d", min(a, b), 7+r.IntN(10))
	}
}

// randomDaySpec returns a spec with seven fields.
func randomDaySpec(r *rand.Rand) string {
	times := []string{"0 0 0", "* * *", "0 * *", "0 30 9", "0 */7 *", "5 0 9-17", "0 0 */2", "0 */15 0-5"}
	return strings.Join([]string{
		times[r.IntN(len(times))],
		randomDays(r, randomDomItem), randomMonth(r), randomDays(r, randomDowItem), randomYear(r),
	}, " ")
}

// TestDescribeRoundTripDays reads back the descriptions of random specs of
// days, months and years, for a parser that joins the day fields by both, by
// either, and by either unless a field starts with a star step.
func TestDescribeRoundTripDays(t *testing.T) {
	const n = 2000
	base := cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Year | cron.Extended
	for name, opts := range map[string]cron.ParseOption{
		"both":   base,
		"either": base | cron.DowOrDom,
		"star":   base | cron.DowOrDom | cron.StepWildcard,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := cron.NewParser(opts)
			r := rand.New(rand.NewPCG(299, 2)) // fixed seed: the same specs on every run
			skipped := 0
			for range n {
				spec := randomDaySpec(r)
				desc, err := readsBackDays(t, p, spec)
				switch {
				case errors.Is(err, errSkipped):
					skipped++
				case err != nil:
					t.Errorf("%q (%s) does not read back as its spec: %v", desc, spec, err)
				}
			}
			t.Logf("%d of %d random specs skipped (%.1f%%)", skipped, n, 100*float64(skipped)/n)
			if skipped*20 > n {
				t.Errorf("%d of %d random specs skipped, want at most 5%%", skipped, n)
			}
		})
	}
}

// readsBackDays reports whether the description of spec, which p parses,
// reads back as a schedule with the same runs, or errSkipped for a schedule
// that never runs. A spec with a year field, that is, one whose last field is
// not "*", also has its years compared.
func readsBackDays(t *testing.T, p cron.Parser, spec string) (string, error) {
	t.Helper()
	want, err := p.Parse(spec)
	if err != nil {
		t.Fatalf("parse %q: %v", spec, err)
	}
	desc, err := p.DescribeSpec(spec)
	if err != nil {
		t.Fatalf("DescribeSpec(%q): %v", spec, err)
	}
	if desc == "never runs" {
		return desc, errSkipped
	}
	got, err := human.New(p).Parse("@lang-en " + desc)
	if err != nil {
		return desc, err
	}
	if !sameRuns(t, want, got) || !strings.HasSuffix(spec, " *") && !sameYears(want, got) {
		return desc, errOtherRuns
	}
	return desc, nil
}

// sameYears reports whether a and b run in the same years from 2026 to 2202:
// whether the first run from the start of each year is the same. It goes on from
// the year of that run, as a year that only one of them has shows as an earlier
// run. No run only means none within the years that Next searches, so it then
// tries the next year. More runs for each year take minutes with the race
// detector and coverage.
func sameYears(a, b cron.Schedule) bool {
	for y := 2026; y <= 2202; y++ {
		from := time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC).Add(-time.Second)
		x := a.Next(from)
		if !x.Equal(b.Next(from)) {
			return false
		}
		if !x.IsZero() {
			y = x.Year()
		}
	}
	return true
}

// hashBounds are the least and most values of the fields of a spec with
// seconds: second, minute, hour, day of the month, month and day of the week.
// The day of the week stops at 6, as the parser's 7 is a second Sunday.
var hashBounds = [6][2]int{{0, 59}, {0, 59}, {0, 23}, {1, 31}, {1, 12}, {0, 6}}

// hashShapes are the shapes of the H items that randomHashItem makes.
var hashShapes = []string{"H", "H(a-b)", "H(b-a)", "H/n", "H(a-b)/n", "H(b-a)/n"}

// randomHashRange returns the ends of a range in a field from lo thru hi, and
// its size. The range has two values or more and is not the whole field. A
// range of the whole field, H(0-59) or the wrapped H(33-32), fits several
// specs: it is read as H, which runs differently under some keys. A range of
// one value, H(5-5), is the value 5: it is read as a plain value, which beside
// a wrapped plain hour range is written as a list (0-14,17-23) and does not
// describe back.
func randomHashRange(r *rand.Rand, lo, hi int) (a, b, size int) {
	field := hi - lo + 1
	for {
		a, b = lo+r.IntN(field), lo+r.IntN(field)
		size = (b-a+field)%field + 1
		if a != b && size < field {
			return a, b, size
		}
	}
}

// randomHashItem returns an H item of a field from lo thru hi, of one of the
// shapes of hashShapes. A step is at most half the field and less than the
// size of its range: a step at or past the size of its range is one fixed
// value, which fits several specs.
func randomHashItem(r *rand.Rand, lo, hi int) string {
	field := hi - lo + 1
	switch r.IntN(6) {
	case 0:
		return "H"
	case 1:
		return "H/" + strconv.Itoa(2+r.IntN(field/2-1))
	case 2, 3:
		a, b, _ := randomHashRange(r, lo, hi)
		return fmt.Sprintf("H(%d-%d)", a, b)
	default:
		a, b, size := randomHashRange(r, lo, hi)
		for size < 3 { // too short for a step
			a, b, size = randomHashRange(r, lo, hi)
		}
		return fmt.Sprintf("H(%d-%d)/%d", a, b, 2+r.IntN(min(field/2, size-1)-1))
	}
}

// hashShape returns the shape of item, an H item of randomHashItem, from
// hashShapes.
func hashShape(item string) string {
	var a, b int
	if _, err := fmt.Sscanf(item, "H(%d-%d)", &a, &b); err != nil && item == "H" {
		return "H"
	} else if err != nil {
		return "H/n"
	}
	shape := "H(a-b)"
	if a > b {
		shape = "H(b-a)"
	}
	if strings.Contains(item, "/") {
		shape += "/n"
	}
	return shape
}

// randomPlain returns plain field i of a spec with seconds, within
// hashBounds: *, a value, a range, or two values. It makes only the ranges
// that plainRange allows.
func randomPlain(r *rand.Rand, i int) string {
	lo, hi := hashBounds[i][0], hashBounds[i][1]
	a, b := lo+r.IntN(hi-lo+1), lo+r.IntN(hi-lo+1)
	switch k := r.IntN(5); {
	case k < 2:
		return "*"
	case k == 2 || a == b:
		return strconv.Itoa(a)
	case k == 3 && plainRange(i, a, b):
		return fmt.Sprintf("%d-%d", a, b)
	default:
		return fmt.Sprintf("%d,%d", min(a, b), max(a, b))
	}
}

// plainRange reports whether a-b, a range of field i, reads back in the
// words DescribeSpec gives it, with or without H. The reader writes these
// ranges as lists, which DescribeSpec gives in other words: in the hours, a
// range of two, 6-7 as 6,7 ("from 6:12 am thru 7:47 am every day, at minutes
// 12 and 47 past each hour" back as "at minutes 12 and 47 during the 6 am
// hour and the 7 am hour"), and a range past midnight, 14-6 as 0-6,14-23
// ("every second from midnight thru 6:59:59 am and 2 pm thru 11:59:59 pm
// every day" back as "every second during the hours of midnight, 1 am, …");
// in the months and the days of the week, the last value and the first, 12-1
// as 12,1 and 6-0 as 6,0 ("on Saturday and Sunday" back as "on Sunday and
// Saturday"). Other ranges past the end of a field read back: 50-10 in the
// minutes, 31-1 and 25-5 in the days of the month, 11-2 in the months, 5-1
// in the days of the week.
func plainRange(i, a, b int) bool {
	lo, hi := hashBounds[i][0], hashBounds[i][1]
	switch i {
	case 2:
		return b-a > 1
	case 4, 5:
		return a != hi || b != lo
	}
	return true
}

// shortMonthStep reports whether dom, the day of the month, is a step over a
// range that wraps or passes the 28th, beside month, a plain field other than
// *. Such a step can leave at most one day in each of the months, as
// H(28-31)/3 does in February: it is described as a fixed day and read
// without the step, so it fits several specs.
func shortMonthStep(dom, month string) bool {
	var a, b, n int
	if _, err := fmt.Sscanf(dom, "H(%d-%d)/%d", &a, &b, &n); err != nil {
		return false
	}
	return month != "*" && !strings.HasPrefix(month, "H") && (a > b || b > 28)
}

// randomHashSpec returns a spec with seconds whose fields are plain but for
// one or two, which are one H item each, and the shapes of those items. No H
// item stands beside a plain value in its field: such a field is given field
// by field, or fits several specs. Beside a fixed minute or hour, the second
// is 0: DescribeSpec gives another second beside them field by field.
func randomHashSpec(r *rand.Rand) (spec string, shapes []string) {
	fields := make([]string, len(hashBounds))
	for i := range hashBounds {
		fields[i] = randomPlain(r, i)
	}
	for _, i := range r.Perm(len(fields))[:1+r.IntN(2)] {
		fields[i] = randomHashItem(r, hashBounds[i][0], hashBounds[i][1])
	}
	for shortMonthStep(fields[3], fields[4]) {
		fields[3] = randomHashItem(r, hashBounds[3][0], hashBounds[3][1])
	}
	if !strings.HasPrefix(fields[0], "H") && (strings.HasPrefix(fields[1], "H") || strings.HasPrefix(fields[2], "H")) {
		fields[0] = "0"
	}
	for _, f := range fields {
		if strings.HasPrefix(f, "H") {
			shapes = append(shapes, hashShape(f))
		}
	}
	return strings.Join(fields, " "), shapes
}

// isLiteral reports whether desc gives a spec field by field.
func isLiteral(desc string) bool {
	return strings.HasPrefix(desc, "second ") || strings.HasPrefix(desc, "minute ")
}

// readsBackHash reports whether the description of spec, which p parses,
// reads as a spec that describes back to it and runs as spec does under 8
// keys, over 400 runs, so that a plain hour range behind a fixed minute is
// reached. It returns errSkipped for a description given field by field or
// one that never runs.
func readsBackHash(t *testing.T, p cron.Parser, spec string) (string, error) {
	t.Helper()
	desc, err := p.DescribeSpec(spec)
	if err != nil {
		t.Fatalf("DescribeSpec(%q): %v", spec, err)
	}
	if desc == "never runs" || isLiteral(desc) {
		return desc, errSkipped
	}
	got, err := human.New(p.WithHashKey("describe")).Spec("@lang-en " + desc)
	if err != nil {
		return desc, err
	}
	if back, err := p.DescribeSpec(got); err != nil || back != desc {
		return desc, fmt.Errorf("%w: %s: %q", errOtherText, got, back)
	}
	for _, key := range hashKeys[:8] {
		keyed := p.WithHashKey(key)
		if !runsAsFor(t, mustParse(t, keyed, spec), mustParse(t, keyed, got), 400) {
			return desc, fmt.Errorf("%w under %q: %s", errOtherRuns, key, got)
		}
	}
	return desc, nil
}

// TestDescribeRoundTripHash reads back the descriptions of random specs with
// H in one or two fields, under a parser with seconds and Hash. Every
// description that is not skipped has to read, describe back and run as its
// spec under 8 keys.
func TestDescribeRoundTripHash(t *testing.T) {
	const n = 2000
	p := cron.FullParser()
	r := rand.New(rand.NewPCG(299, 3)) // fixed seed: the same specs on every run
	outcomes := map[string]int{}
	made, read := map[string]int{}, map[string]int{}
	for range n {
		spec, shapes := randomHashSpec(r)
		for _, s := range shapes {
			made[s]++
		}
		desc, err := readsBackHash(t, p, spec)
		outcome := hashOutcome(desc, err)
		outcomes[outcome]++
		switch outcome {
		case "read":
			for _, s := range shapes {
				read[s]++
			}
		case "never runs", "field by field":
		default:
			t.Errorf("%q (%s) does not read back as its spec: %v", desc, spec, err)
		}
	}
	checkHashCounts(t, n, outcomes, made, read)
}

// hashOutcome names what readsBackHash gave for desc: "read", one of the two
// reasons to skip it, or the kind of its error.
func hashOutcome(desc string, err error) string {
	switch {
	case err == nil:
		return "read"
	case errors.Is(err, errSkipped) && desc == "never runs":
		return "never runs"
	case errors.Is(err, errSkipped):
		return "field by field"
	case errors.Is(err, errOtherRuns):
		return "other runs"
	case errors.Is(err, errOtherText):
		return "other text"
	default:
		return "no reading"
	}
}

// checkHashCounts logs what TestDescribeRoundTripHash made, skipped and read,
// and fails when more than 60% of its n specs were skipped or a shape of
// hashShapes was never read.
func checkHashCounts(t *testing.T, n int, outcomes, made, read map[string]int) {
	t.Helper()
	skipped := outcomes["never runs"] + outcomes["field by field"]
	t.Logf("%d of %d random specs skipped (%.1f%%): %d never run, %d given field by field",
		skipped, n, 100*float64(skipped)/float64(n), outcomes["never runs"], outcomes["field by field"])
	t.Logf("%d read back; %d with other runs, %d with another description, %d not read",
		outcomes["read"], outcomes["other runs"], outcomes["other text"], outcomes["no reading"])
	for _, s := range hashShapes {
		t.Logf("%-8s made %4d, read back %4d", s, made[s], read[s])
		if read[s] == 0 {
			t.Errorf("no spec with an item %s read back", s)
		}
	}
	if skipped*5 > n*3 {
		t.Errorf("%d of %d random specs skipped, want at most 60%%", skipped, n)
	}
}

// roundTripIntervals are the durations of TestDescribeRoundTripIntervals.
var roundTripIntervals = []string{
	"500ms", "1s", "1.5s", "1.7s", "90m", "0s", "-1h", "1h30m", "1m0.5s", "100us", "24h", "48h", "168h", "01.s.1s",
	"+1.5s", "1.5s1ms", ".5s", "999999999ns", "30s", "2m", "1ns", "-0.5s", "3.000000001s",
}

// intervalForms are the forms of an interval's description that
// TestDescribeRoundTripIntervals has to meet.
var intervalForms = map[string]*regexp.Regexp{
	"cut":                regexp.MustCompile(`, cut to whole seconds\)$`),
	"rounded to seconds": regexp.MustCompile(`, rounded up to whole seconds\)$`),
	"rounded to minimum": regexp.MustCompile(`, rounded up to the \S+ minimum\)$`),
	"part of a second":   regexp.MustCompile(`^every \S*(\.\d+s|ms|µs|ns) from `),
	"from the epoch":     regexp.MustCompile(` from Unix epoch`),
}

// intervalParsers returns parsers with each minimum, with and without
// EveryRoundUp and AlignEvery.
func intervalParsers() []cron.Parser {
	const fields = cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor
	var parsers []cron.Parser
	for _, least := range []time.Duration{
		-time.Second, 0, 1, 500 * time.Millisecond, time.Second, 1500 * time.Millisecond, 61500 * time.Millisecond, time.Minute,
	} {
		for _, options := range []cron.ParseOption{0, cron.EveryRoundUp, cron.AlignEvery, cron.EveryRoundUp | cron.AlignEvery} {
			parsers = append(parsers, cron.MustNewParser(fields|options).WithMinEveryInterval(least))
		}
	}
	return parsers
}

// TestDescribeRoundTripIntervals checks that the description of every interval
// reads back, whatever the parser's minimum does to it.
func TestDescribeRoundTripIntervals(t *testing.T) {
	durations := roundTripIntervals
	if strconv.IntSize == 64 { // the reader's limit is an int of seconds
		durations = append(slices.Clone(durations), "2562047h47m16.854775807s")
	}
	met := map[string]int{}
	for _, p := range intervalParsers() {
		for _, d := range durations {
			for _, word := range []string{"@every ", "@every_start ", "@every_aligned "} {
				if _, err := p.Parse(word + d); err != nil {
					continue // below the minimum
				}
				desc := checkIntervalReadsBack(t, p, word+d)
				for name, form := range intervalForms {
					if form.MatchString(desc) {
						met[name]++
					}
				}
			}
		}
	}
	t.Logf("read back: %v", met)
	for name := range intervalForms {
		if met[name] == 0 {
			t.Errorf("no description with the form %q", name)
		}
	}
}

// checkIntervalReadsBack checks that the description of spec reads back as an
// interval with the same runs, and returns it. A start off the grid of the epoch
// and the description of the reading tell @every_start from @every_aligned.
func checkIntervalReadsBack(t *testing.T, p cron.Parser, spec string) string {
	t.Helper()
	desc, err := p.DescribeSpec(spec)
	if err != nil {
		t.Fatalf("DescribeSpec(%q): %v", spec, err)
	}
	got, err := human.New(p).Spec("@lang-en " + desc)
	if err != nil {
		t.Errorf("%q (%s) does not read back: %v", desc, spec, err)
		return desc
	}
	if !sameRunsFrom(mustParse(t, p, spec), mustParse(t, p, got), time.Date(2027, 3, 3, 10, 5, 20, 0, time.UTC), 5) {
		t.Errorf("%q (%s) reads back as %q, with other runs", desc, spec, got)
	}
	interval, _, _ := strings.Cut(desc, " (written")
	if again, err := p.DescribeSpec(got); err != nil || again != interval {
		t.Errorf("%q (%s) reads back as %q, which is %q, %v", desc, spec, got, again, err)
	}
	return desc
}
