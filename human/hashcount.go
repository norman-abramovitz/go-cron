// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	mathbits "math/bits"
	"slices"
	"strconv"
)

// runCount is a count as the words give it, "4 runs" or "1 or 2 runs": lo,
// and hi, which is lo for a single count.
type runCount struct {
	lo, hi int
	words  span
}

// The words that count runs.
const (
	wordRun  = "run"
	wordRuns = "runs"
	wordPast = "past"
)

// isCount reports whether a count of one of nouns, "4 runs" or "1 or 2
// runs", starts n words on.
func (r *reader) isCount(n int, nouns ...string) bool {
	if !isNumber(r.next(n)) {
		return false
	}
	if r.next(n+1) == wordOr && isNumber(r.next(n+2)) {
		n += 2
	}
	return slices.Contains(nouns, r.next(n+1))
}

// count reads a count, which isCount or dateCount found, and its noun: "4
// runs", "1 or 2 runs", "4 or 5 hours", "2 to 4 days". The fewer come first.
func (r *reader) count() (runCount, error) {
	start := r.pos
	c := runCount{lo: number(r.next(0))}
	c.hi = c.lo
	r.pos++
	or := r.takeAny(wordOr, wordTo) != ""
	if or {
		c.hi = number(r.next(0))
		r.pos++
	}
	noun, _ := unitName(r.next(0)) // "run", "hour", "day" or "month"
	r.pos++
	c.words = r.since(start)
	if or && c.hi <= c.lo {
		return c, oneError(r.text, c.words, ErrNoteMismatch, "%q has to name the fewer %ss first", r.at(c.words), noun)
	}
	return c, nil
}

// topLead returns how many words a time in front of a count of runs has,
// with the comma after it: "at the top of the hour," and "at 30 minutes past
// the hour," lead "4 runs in every day". It returns 0 if none comes next.
func (r *reader) topLead() int {
	mark := r.pos
	defer func() { r.pos = mark }()
	switch {
	case !r.take("at"):
		return 0
	case r.take(wordThe, "top", "of"):
	case !isNumber(r.next(0)):
		return 0
	default:
		r.pos++
		if r.takeAny(unitMinute, unitMinute+"s") == "" || !r.take(wordPast) {
			return 0
		}
	}
	if !r.take(wordThe, unitHour, ",") || !r.isCount(0, wordRun, wordRuns) {
		return 0
	}
	return r.pos - mark
}

// isCounted reports whether a time whose runs are counted comes next.
func (r *reader) isCounted() bool { return r.isCount(0, wordRun, wordRuns) || r.topLead() > 0 }

// counted reads a time whose runs it counts, which isCounted found: a hashed
// step, "4 runs in every hour, 15 minutes apart, starting from a fixed
// minute" (H2, H23, H24), and its minutes in front of it, "at the top of the
// hour, 4 runs in every day, 6 hours apart, starting from a fixed hour"; or a
// fixed value beside another value of its field, "1 or 2 runs in every hour,
// at the top of the hour and a fixed minute past it" (H4–H6, H13, H15, H21).
// The count has to be the runs that the values of its field can give.
func (r *reader) counted() error {
	ts := &timeSet{seconds: []int{0}}
	lead := r.topLead() > 0
	if lead {
		if err := r.leadMinute(ts); err != nil {
			return err
		}
	}
	start := r.pos
	c, err := r.count()
	if err != nil {
		return err
	}
	place, err := r.countUnit(ts, start, lead)
	if err != nil {
		return err
	}
	r.phrase.times, r.runs, r.runsPlace = ts, c, place
	return nil
}

// leadMinute reads the minute in front of a count, which topLead found, and
// its comma: "at the top of the hour,", "at 30 minutes past the hour,".
func (r *reader) leadMinute(ts *timeSet) error {
	r.pos++ // "at"
	if r.take(wordThe, "top", "of") {
		ts.minutes = []int{0}
	} else {
		n, err := r.value(unitMinute, mostValue, r.pos-1)
		if err != nil {
			return err
		}
		ts.minutes = []int{n}
		r.pos += 2 // the unit and "past"
	}
	r.pos += 3 // "the hour,"
	return nil
}

// countUnit reads what follows a count, which starts at start, and returns
// the place of the field that it counts: "in every minute" the seconds, "in
// every hour" the minutes, "in every day" the hours, and "within" or "past"
// the seconds (H24). lead is whether minutes come in front of the count,
// which only the hours take.
func (r *reader) countUnit(ts *timeSet, start int, lead bool) (int, error) {
	if !lead && (r.next(0) == wordWithin || r.next(0) == wordPast) {
		return placeSecond, r.secondsIn(ts)
	}
	if err := r.want("in", wordEvery); err != nil {
		return 0, err
	}
	switch {
	case r.take(unitDay):
		return placeHour, r.countedHours(ts, start, lead)
	case lead:
		return 0, r.unexpected()
	case r.take(unitHour):
		return placeMinute, r.countedIn(ts, placeMinute)
	case r.take(unitMinute):
		ts.seconds = nil
		return placeSecond, r.countedIn(ts, placeSecond)
	}
	return 0, r.unexpected()
}

// countedHours reads a count of hours in every day after "in every day":
// behind its minutes, a step, ", 6 hours apart, starting from a fixed hour",
// and otherwise, a fixed hour beside another hour: ", at 9 am and the top of
// a fixed hour" (H13), ", at the top of a fixed hour and a fixed hour" (H21).
// The count starts at start.
func (r *reader) countedHours(ts *timeSet, start int, lead bool) error {
	if lead {
		return r.stepInto(ts, placeHour, hashItem{field: unitHour, hi: lastHour, whole: true})
	}
	if !r.take(",", "at") {
		s := r.since(start)
		return oneError(r.text, s, ErrMissingWord,
			"%q needs its minutes in front of it, as in \"at the top of the hour, %[1]s\"", r.at(s))
	}
	ts.minutes = []int{0}
	if r.take(wordThe, "top", "of") { // H21
		return r.fixedPair(ts, placeHour)
	}
	h, err := r.hourClock() // H13
	if err != nil {
		return err
	}
	ts.hours = []int{h}
	if err := r.want(wordAnd, wordThe, "top", "of"); err != nil {
		return err
	}
	return r.addFixed(ts, placeHour, true)
}

// countedIn reads what follows a count of seconds in every minute or of
// minutes in every hour: the range or hours of a step, and the step,
// "between minutes 0 and 29, 10 minutes apart, starting from a fixed minute"
// (H2), the hours of an hour step behind it (H23), or two values (H4–H6,
// H21).
func (r *reader) countedIn(ts *timeSet, place int) error {
	h := hashItem{field: timeFields[place], hi: timeMost[place], whole: true}
	if r.take("between") {
		if err := r.between(&h); err != nil {
			return err
		}
		return r.stepInto(ts, place, h)
	}
	placed := r.next(0) != ","
	if err := r.hourPlace(ts, place); err != nil {
		return err
	}
	if r.take(",", "at") {
		return r.overlap(ts, place)
	}
	if err := r.stepInto(ts, place, h); err != nil {
		return err
	}
	if !placed && r.next(0) == "," && r.next(1) == wordEvery && isNumber(r.next(2)) && r.next(3) == unitHour+"s" {
		r.pos++
		return r.stepJoin(ts) // H23
	}
	return nil
}

// hourPlace reads the hours that a step or two values of the field at place
// run in, if there are any: "from 9 am thru 5 pm", "during the 9 am hour and
// the 5 pm hour", "from midnight thru 5 am and during the 11 pm hour",
// "during the midnight hour and from 6 pm thru 11 pm". Seconds run in every
// minute of them: "from 9 am thru 5:59 pm".
func (r *reader) hourPlace(ts *timeSet, place int) error {
	switch {
	case r.next(0) == wordFrom && r.isClock(1) && place == placeSecond:
		ranges, err := r.clockRanges()
		if err != nil {
			return err
		}
		ts.hours, err = r.hoursOf(ranges, runEnds{last: clock{minute: mostValue, second: mostValue}, loose: true})
		ts.spans = true
		return err
	case r.next(0) == wordFrom && r.isClock(1):
		return r.everyHourFrom(ts, wordDuring)
	case !r.take(wordDuring):
		return nil
	}
	var err error
	if ts.hours, err = r.hourNames(); err != nil {
		return err
	}
	if len(ts.hours) == 1 && r.next(0) == wordAnd && r.next(1) == wordFrom {
		r.pos++
		more, err := r.hourRange()
		ts.hours, ts.spans = unique(append(ts.hours, more...)), true
		return err
	}
	return nil
}

// secondsIn reads the minutes and hours of a count of seconds after the
// count: "within minute 5 in every hour", "past the top of every hour" (H24).
// An "every day" after the hours is the choice of days.
func (r *reader) secondsIn(ts *timeSet) error {
	ts.seconds = nil
	var err error
	switch {
	case r.next(0) == wordWithin && (r.next(1) == unitMinute || r.next(1) == unitMinute+"s"):
		r.pos++
		if err = r.minuteValues(ts); err == nil && !r.isHourCount() {
			err = r.hourJoin(ts)
		}
	case r.take(wordPast, wordThe, "top", "of"):
		ts.minutes = []int{0}
		err = r.topHours(ts)
	default:
		err = r.unexpected()
	}
	if err != nil {
		return err
	}
	if start := r.pos; r.take(wordEvery, unitDay) {
		if err := r.addClause(clauseDays, r.since(start)); err != nil {
			return err
		}
	}
	return r.stepInto(ts, placeSecond, hashItem{field: unitSecond, hi: mostValue, whole: true})
}

// overlap reads two values of the field at place after ", at", of which one
// or both are fixed: "the top of the hour and a fixed minute past it" (H4),
// "the top of the hour and every 15 minutes starting from a fixed minute"
// (H5), "a fixed minute and a fixed minute between minutes 0 and 29" (H6).
func (r *reader) overlap(ts *timeSet, place int) error {
	if place != placeMinute || !r.take(wordThe, "top", "of", wordThe, unitHour, wordAnd) {
		return r.fixedPair(ts, place)
	}
	ts.minutes = []int{0}
	if !r.take(wordEvery) {
		if err := r.addFixed(ts, place, true); err != nil {
			return err
		}
		return r.want(wordPast, wordIt)
	}
	h := hashItem{field: unitMinute, hi: mostValue, whole: true}
	var err error
	if h.step, err = r.stepAmount(unitMinute); err != nil {
		return err
	}
	if err := r.want(wordStarting, wordFrom); err != nil {
		return err
	}
	if h.words, err = r.startFixed(unitMinute); err != nil {
		return err
	}
	r.hashInto(ts, place, h)
	return nil
}

// fixedPair reads two fixed values of the field at place: "a fixed minute
// and a fixed minute between minutes 0 and 29". A choice after the second,
// ", either …", is not its own: it could go to either value.
func (r *reader) fixedPair(ts *timeSet, place int) error {
	if err := r.addFixed(ts, place, true); err != nil {
		return err
	}
	if err := r.want(wordAnd); err != nil {
		return err
	}
	return r.addFixed(ts, place, false)
}

// addFixed reads a fixed value of the field at place into ts, beside its
// other values. alts is whether a choice of its range, ", either …", can
// follow it.
func (r *reader) addFixed(ts *timeSet, place int, alts bool) error {
	if !r.isFixed(0) {
		return r.unexpected()
	}
	h, err := r.fixedValue(timeFields[place], alts)
	if err != nil {
		return err
	}
	r.hashInto(ts, place, h)
	return nil
}

// stepInto reads the distance of a step, ", 15 minutes apart, starting from
// a fixed minute", into h and adds h to ts as the field at place.
func (r *reader) stepInto(ts *timeSet, place int, h hashItem) error {
	if err := r.apart(h.field, &h); err != nil {
		return err
	}
	r.hashInto(ts, place, h)
	return nil
}

// hashInto adds h to ts as an H item of the field at place, beside its other
// values, and to the phrase.
func (r *reader) hashInto(ts *timeSet, place int, h hashItem) {
	ts.hashed[place] = append(ts.hashed[place], h)
	r.addHash(h)
}

// apart reads the distance of a step of field, and where it starts: ", 15
// minutes apart, starting from a fixed minute". The words of h are those of
// the fixed start.
func (r *reader) apart(field string, h *hashItem) error {
	if err := r.want(","); err != nil {
		return err
	}
	var err error
	if h.step, err = r.stepAmount(field); err != nil {
		return err
	}
	if err := r.want("apart", ",", wordStarting, wordFrom); err != nil {
		return err
	}
	h.words, err = r.startFixed(field)
	return err
}

// stepAmount reads the distance of a step of field and its unit: "15
// minutes". It is from 1 to the most a value of the field can be.
func (r *reader) stepAmount(field string) (int, error) {
	if !isNumber(r.next(0)) {
		return 0, r.unexpected()
	}
	at := r.words[r.pos].at
	n := number(r.next(0))
	r.pos++
	if err := r.checkAmount(n, at, fieldMost(field)); err != nil {
		return 0, err
	}
	return n, r.want(field + "s")
}

// startFixed reads the fixed start of a step of field, "a fixed minute", and
// returns its words.
func (r *reader) startFixed(field string) (span, error) {
	start := r.pos
	if err := r.want("a", "fixed", field); err != nil {
		return span{}, err
	}
	return r.since(start), nil
}

// isHourCount reports whether a count of hours, "during 4 hours in every
// day", comes next.
func (r *reader) isHourCount() bool {
	return r.next(0) == wordDuring && r.isCount(1, unitHour, unitHour+"s")
}

// hourCount reads a hashed step of the hours behind minutes, which
// isHourCount found: "during 4 hours in every day, 6 hours apart, starting
// from a fixed hour" (H14, H22).
func (r *reader) hourCount(ts *timeSet) error {
	r.pos++ // "during"
	c, err := r.count()
	if err != nil {
		return err
	}
	if err := r.want("in", wordEvery, unitDay); err != nil {
		return err
	}
	ts.hours = nil
	r.runs, r.runsPlace = c, placeHour
	return r.stepInto(ts, placeHour, hashItem{field: unitHour, hi: lastHour, whole: true})
}

// checkRuns returns an error if the text counts the runs of a field, and the
// values of the field can't give that count. A choice of a fixed value's
// range behind the time, "either minute 0 or …", counts as well.
func (r *reader) checkRuns() error {
	if r.runs.words.n == 0 || r.phrase.times == nil {
		return nil
	}
	ts, place := r.phrase.times, r.runsPlace
	return r.checkCount(r.runs, ts.lists()[place], ts.hashed[place], timeMost[place])
}

// checkCount returns an error at the words of c unless c is how many values
// the field has, its plain values and its H items together, from 0 to most:
// one count, or the fewest and the most when the hash decides (H2).
func (r *reader) checkCount(c runCount, plain []int, items []hashItem, most int) error {
	lo, hi := fieldCounts(plain, items, most)
	if c.lo == lo && c.hi == hi {
		return nil
	}
	want := strconv.Itoa(lo)
	if hi != lo {
		want += " or " + strconv.Itoa(hi)
	}
	return oneError(r.text, c.words, ErrNoteMismatch, "%q is not how often it runs, which is %s", r.at(c.words), want)
}

// fieldCounts returns the fewest and the most values a field has, its plain
// values and the values its H items take, from 0 to most. Every H takes the
// same hash, so the count walks the hash values until the items repeat.
func fieldCounts(plain []int, items []hashItem, most int) (lo, hi int) {
	period := uint64(1)
	for _, h := range items {
		n := hashPeriod(h, most)
		period = period / gcd(period, n) * n
	}
	var base uint64
	for _, v := range plain {
		base |= 1 << v
	}
	lo = most + 1
	for hv := range period {
		bits := base
		for _, h := range items {
			for _, v := range hashValues(h, most, hv) {
				bits |= 1 << v
			}
		}
		n := mathbits.OnesCount64(bits)
		lo, hi = min(lo, n), max(hi, n)
	}
	return lo, hi
}

// hashSize returns how many values the range of h has, from 0 to most,
// past the end if it wraps.
func hashSize(h hashItem, most int) uint64 {
	if h.lo > h.hi {
		return uint64(most - h.lo + 1 + h.hi + 1)
	}
	return uint64(h.hi - h.lo + 1)
}

// hashPeriod returns after how many hash values h takes the same values
// again: the size of its range, the step, or for a step past the range, which
// takes the rest of the hash, the step times the size.
func hashPeriod(h hashItem, most int) uint64 {
	size, step := hashSize(h, most), uint64(h.step)
	switch {
	case step == 0:
		return size
	case step <= size:
		return step
	}
	return step * size
}

// hashValues returns the values h takes, from 0 to most, under the hash
// value hv, as the parser picks them: a single value is lo + hv % size, and
// a step starts at hv % step, or when that is past the range, at hv / step %
// size. A range past the end of the field wraps.
func hashValues(h hashItem, most int, hv uint64) []int {
	size, field := hashSize(h, most), uint64(most+1)
	if h.step == 0 {
		return []int{int((uint64(h.lo) + hv%size) % field)} // #nosec G115 -- below most
	}
	step := uint64(h.step)
	first := hv % step
	if first >= size {
		first = hv / step % size
	}
	var vals []int
	for v := first; v < size; v += step {
		vals = append(vals, int((uint64(h.lo)+v)%field)) // #nosec G115 -- below most
	}
	return vals
}

// gcd is the greatest common divisor of a and b.
func gcd(a, b uint64) uint64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
