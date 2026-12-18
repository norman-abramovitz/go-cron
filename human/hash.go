// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

// hashItem is an H item of a cron field, a value the hash key fixes, and the
// words that stand for it: "a fixed minute between minutes 0 and 29" is
// H(0-29) in the minutes.
type hashItem struct {
	field  string // unitSecond, unitMinute, unitHour, fieldDom, fieldMonth or fieldDow
	lo, hi int    // the range the value is picked from; lo > hi wraps
	step   int    // 0 for one fixed value
	whole  bool   // the range is the whole field, which the item doesn't write
	ranged bool   // the words give the range
	words  span   // "a fixed minute"
}

// cron returns h as an item of a cron field: "H", "H(0-29)", "H(50-10)/15" or
// "H/15".
func (h hashItem) cron() string {
	text := "H"
	if !h.whole {
		text += "(" + strconv.Itoa(h.lo) + "-" + strconv.Itoa(h.hi) + ")"
	}
	if h.step > 0 {
		text += "/" + strconv.Itoa(h.step)
	}
	return text
}

// The places of the second, minute and hour fields in a timeSet.
const (
	placeSecond = iota
	placeMinute
	placeHour
)

// timeFields are the fields of a timeSet, and timeMost the most each value
// can be.
var (
	timeFields = [3]string{unitSecond, unitMinute, unitHour}
	timeMost   = [3]int{mostValue, mostValue, lastHour}
)

// lists returns the plain values of ts, field by field.
func (ts *timeSet) lists() [3][]int { return [3][]int{ts.seconds, ts.minutes, ts.hours} }

// isEvery reports whether ts runs at every value of the field at place.
func (ts *timeSet) isEvery(place int) bool {
	return ts.lists()[place] == nil && len(ts.hashed[place]) == 0
}

// lacks reports whether ts leaves out a value of the field at place. A field
// with a fixed value leaves out all others.
func (ts *timeSet) lacks(place int) bool {
	return len(ts.hashed[place]) > 0 || isPart(ts.lists()[place], timeMost[place])
}

// field returns the field at place as a cron field: the plain values first,
// then the H items. Beside an H item, hours read as ranges that run past
// midnight are one range, as a description gives such a range in two parts:
// "from midnight thru 5 am and 8 pm thru 11 pm" is 20-5.
func (ts *timeSet) field(place int) string {
	list, most := ts.lists()[place], timeMost[place]
	if !ts.hasHash() {
		return fieldOf(list, most)
	}
	var items []string
	if len(list) > 0 || len(ts.hashed[place]) == 0 {
		items = append(items, ts.plainField(place))
	}
	for _, h := range ts.hashed[place] {
		items = append(items, h.cron())
	}
	return strings.Join(items, ",")
}

// plainField returns the plain values of the field at place as a cron field.
// Hours read as ranges, or as an hour step over ranges, are one range when
// they run past midnight: "20-5", "20-10/2".
func (ts *timeSet) plainField(place int) string {
	list := ts.lists()[place]
	if place == placeHour && (ts.spans || ts.step > 0) {
		if wrapped, ok := wrappedHours(list, max(ts.step, 1)); ok {
			return wrapped
		}
	}
	return fieldOf(list, timeMost[place])
}

// wrappedHours returns list, sorted hours n apart, as one range past
// midnight, "20-5" for 0 thru 5 and 20 thru 23, "20-10/2" for every 2 hours
// from 8 pm thru 10 am, if it is one: its last hour and n are its first hour
// of the next day, and it has one gap.
func wrappedHours(list []int, n int) (string, bool) {
	k := len(list)
	if k < 2 || list[0]+lastHour+1-list[k-1] != n {
		return "", false
	}
	gap := 0
	for i := 1; i < k; i++ {
		if list[i] == list[i-1]+n {
			continue
		}
		if gap > 0 {
			return "", false
		}
		gap = i
	}
	if gap == 0 {
		return "", false // every hour, or one step over the whole day
	}
	wrapped := strconv.Itoa(list[gap]) + "-" + strconv.Itoa(list[gap-1])
	if n > 1 {
		wrapped += "/" + strconv.Itoa(n)
	}
	return wrapped, true
}

// hasHash reports whether a field of ts has an H item.
func (ts *timeSet) hasHash() bool {
	return len(ts.hashed[placeSecond])+len(ts.hashed[placeMinute])+len(ts.hashed[placeHour]) > 0
}

// endList returns the plain values of the field at place for the ends of a
// run, nil, which is every value, when the field has an H item.
func (ts *timeSet) endList(place int) []int {
	if len(ts.hashed[place]) > 0 {
		return nil
	}
	return ts.lists()[place]
}

// wordEither joins the two parts of a fixed value's range past the end of
// its field.
const wordEither = "either"

// isFixed reports whether a fixed value, "a fixed minute", starts n words on.
func (r *reader) isFixed(n int) bool { return r.next(n) == "a" && r.next(n+1) == "fixed" }

// addHash adds h to the phrase, and the words of h as an item of its field.
// A date goes into its cron field behind the plain values there.
func (r *reader) addHash(h hashItem) {
	r.hashes = append(r.hashes, h)
	it := item{h.field, h.cron(), h.words}
	if to := r.dateField(h.field); to != nil {
		r.addTo(to, it)
		return
	}
	r.items = append(r.items, it)
}

// fixedInto reads a fixed value of the field at place into ts, in place of
// its plain values.
func (r *reader) fixedInto(ts *timeSet, place int) error {
	h, err := r.fixed(timeFields[place])
	if err != nil {
		return err
	}
	switch place {
	case placeSecond:
		ts.seconds = nil
	case placeMinute:
		ts.minutes = nil
	default:
		ts.hours = nil
	}
	ts.hashed[place] = append(ts.hashed[place], h)
	r.addHash(h)
	return nil
}

// fixed reads a value of field that the hash key fixes, from "a" on: "a fixed
// minute", and a range, if one follows: "between minutes 0 and 29", "between
// the hours of 9 am and 5 pm", or ", either minute 0 or between minutes 50 and
// 59," which a comma closes.
func (r *reader) fixed(field string) (hashItem, error) { return r.fixedValue(field, true) }

// fixedValue is fixed. alts is whether a choice of the range, ", either …",
// can follow the value.
func (r *reader) fixedValue(field string, alts bool) (hashItem, error) {
	start := r.pos
	r.pos += 2 // "a fixed"
	if r.next(0) != field {
		return hashItem{}, r.unexpected()
	}
	r.pos++
	h := hashItem{field: field, hi: fieldMost(field), whole: true, words: r.since(start)}
	var err error
	switch {
	case field == unitHour && r.take("between", wordThe, "hours", "of"):
		err = r.hourSpan(&h)
	case field != unitHour && r.take("between"):
		err = r.between(&h)
	case alts && r.next(0) == "," && r.next(1) == wordEither && r.altsField(1) == field:
		r.pos++
		if err = r.alts(&h); err == nil {
			r.take(",")
		}
	}
	return h, err
}

// fieldMost returns the most a value of field, a second, minute, hour, day of
// the month, month or day of the week, can be.
func fieldMost(field string) int {
	switch field {
	case unitHour:
		return lastHour
	case fieldDom:
		return lastDay
	case fieldMonth:
		return lastMonth
	case fieldDow:
		return lastWeekday
	}
	return mostValue
}

// withRange returns h with the range from lo thru hi, which the words give. A
// range of the whole field is plain H.
func (h hashItem) withRange(lo, hi int) hashItem {
	h.lo, h.hi, h.ranged = lo, hi, true
	h.whole = lo == fieldLeast(h.field) && hi == fieldMost(h.field)
	return h
}

// between reads the range of a fixed second or minute after "between":
// "minutes 0 and 29".
func (r *reader) between(h *hashItem) error {
	if err := r.want(h.field + "s"); err != nil {
		return err
	}
	lo, err := r.value(h.field, mostValue, r.pos-1)
	if err != nil {
		return err
	}
	if err := r.want(wordAnd); err != nil {
		return err
	}
	hi, err := r.value(h.field, mostValue, r.pos-1)
	*h = h.withRange(lo, hi)
	return err
}

// hourSpan reads the range of a fixed hour after "between the hours of": "9 am
// and 5 pm".
func (r *reader) hourSpan(h *hashItem) error {
	lo, err := r.hourClock()
	if err != nil {
		return err
	}
	if err := r.want(wordAnd); err != nil {
		return err
	}
	hi, err := r.hourClock()
	*h = h.withRange(lo, hi)
	return err
}

// altsField returns the field that the unit after "either", n words on,
// names: "either minute 0", "either between minutes 0 and 10".
func (r *reader) altsField(n int) string {
	unit := r.next(n + 1)
	if unit == wordBetween {
		unit = r.next(n + 2)
	}
	field, _ := unitName(unit)
	return field
}

// altPart is one part of a wrapped range after "either", from lo thru hi.
type altPart struct{ lo, hi int }

// alts reads the two parts of a wrapped range from "either" on, low to high,
// into h: "either minute 0 or between minutes 50 and 59" is the range from 50
// thru 0. The first part starts at the first value of the field and the
// second ends at the last, so that the two are one range past the end.
func (r *reader) alts(h *hashItem) error {
	start := r.pos
	r.pos++ // "either"
	first, err := r.altPart(h.field)
	if err != nil {
		return err
	}
	if err := r.want(wordOr); err != nil {
		return err
	}
	last, err := r.altPart(h.field)
	if err != nil {
		return err
	}
	most := fieldMost(h.field)
	if first.lo != 0 || last.hi != most || first.hi >= last.lo {
		s := r.since(start)
		if h.field == fieldMonth {
			return oneError(r.text, s, ErrNoCronForm, "%q has no cron spec: %s", r.at(s), monthRange)
		}
		return oneError(r.text, s, ErrNoCronForm,
			"%q has no cron spec: the first part has to start at %[2]s %[3]d and the second end at %[2]s %[4]d, after the first",
			r.at(s), h.field, fieldLeast(h.field), most)
	}
	*h = h.withRange(last.lo, first.hi)
	return nil
}

// altPart reads a part of a wrapped range of field: "minute 0" or "between
// minutes 50 and 59".
func (r *reader) altPart(field string) (altPart, error) {
	between := r.take("between")
	unit := field
	if between {
		unit += "s"
	}
	if r.next(0) != unit {
		return altPart{}, r.unexpected()
	}
	r.pos++
	lo, err := r.value(field, fieldMost(field), r.pos-1)
	if err != nil || !between {
		return altPart{lo, lo}, err
	}
	if err := r.want(wordAnd); err != nil {
		return altPart{}, err
	}
	hi, err := r.value(field, fieldMost(field), r.pos-1)
	return altPart{lo, hi}, err
}

// lateAlts reads a choice of a fixed value after the clause that has it:
// "either minute 0 or between minutes 50 and 59". It goes to the one fixed
// value of its unit that the text gives without a range. A choice of days of
// the month has no unit (lateDayAlts).
func (r *reader) lateAlts() error {
	if r.isDayAlts(0) {
		return r.lateDayAlts()
	}
	field := r.altsField(0)
	at := -1
	for i, h := range r.hashes {
		if h.field != field || h.step > 0 || h.ranged {
			continue
		}
		if at >= 0 {
			at = -1 // two of them
			break
		}
		at = i
	}
	if at < 0 {
		return r.noAlts(field)
	}
	h := r.hashes[at]
	if err := r.alts(&h); err != nil {
		return err
	}
	r.setHash(at, h)
	return nil
}

// How the range of a fixed month or day of the week is written, which a
// choice with "either" does not give.
const (
	monthRange = `a fixed month takes its range as "between November and February"`
	weekRange  = `a fixed day of the week takes its range as "between Friday and Monday"`
)

// noAlts returns the error for a late choice with "either" of field, as
// altsField gives it, that has no fixed value to go to. A choice of seconds,
// minutes or hours needs one of its unit without a range; a choice of months
// or days of the week is never written with "either".
func (r *reader) noAlts(field string) error {
	w := r.words[r.pos].at
	if slices.Contains(timeFields[:], field) {
		return oneError(r.text, w, ErrMisplacedWord,
			"%q needs one fixed %s without a range in front of it, as in \"at a fixed minute past the hour, either …\"",
			r.at(w), field)
	}
	_, month := monthNumber(field)
	_, day := dayNumber(field)
	switch {
	case month || field == fieldMonth:
		return oneError(r.text, w, ErrMisplacedWord, "%q does not fit here; %s", r.at(w), monthRange)
	case day:
		return oneError(r.text, w, ErrMisplacedWord, "%q does not fit here; %s", r.at(w), weekRange)
	}
	return oneError(r.text, w, ErrMisplacedWord, "%q does not fit here; a choice with \"either\" is of seconds, minutes or hours, "+
		"as in \"either minute 0 or between minutes 50 and 59\", or of days of the month, "+
		"as in \"either the 1st or between the 10th and 31st\"", r.at(w))
}

// setHash replaces the H item at place i with h, in the phrase, in its time,
// and among the items.
func (r *reader) setHash(i int, h hashItem) {
	r.hashes[i] = h
	for j, it := range r.items {
		if it.words == h.words && it.field == h.field {
			r.items[j].cron = h.cron()
		}
	}
	r.rewriteDate(h.field)
	if r.phrase.times == nil {
		return
	}
	for place, list := range r.phrase.times.hashed {
		for j, old := range list {
			if old.words == h.words {
				r.phrase.times.hashed[place][j] = h
			}
		}
	}
}

// keyUnits name the fields of H items in the hash key clause.
var keyUnits = map[string]string{
	unitSecond: unitSecond, unitMinute: unitMinute, unitHour: unitHour,
	fieldDom: unitDay, fieldDow: unitDay, fieldMonth: unitMonth,
}

// isHashKey reports whether the hash key clause comes next.
func (r *reader) isHashKey() bool {
	return r.next(0) == ";" && r.next(1) == wordThe && r.next(2) == "hash" && r.next(3) == "key"
}

// hashKey reads the hash key clause, which closes a text: "; the hash key
// fixes the minute and the hour". It names each fixed value once, a unit with
// two of them as "both minutes".
func (r *reader) hashKey() error {
	r.pos++ // ";"
	start := r.pos
	if err := r.want(wordThe, "hash", "key", "fixes"); err != nil {
		return err
	}
	named := map[string]int{}
	twice := false
	err := r.list(func() (bool, error) {
		unit, n := r.keyUnit()
		if n == 0 {
			return false, nil
		}
		_, again := named[unit]
		twice = twice || again
		named[unit] += n
		return true, nil
	})
	if err != nil {
		return err
	}
	if r.pos < len(r.words) {
		return r.unexpected()
	}
	fixed := map[string]int{}
	for _, h := range r.hashes {
		fixed[keyUnits[h.field]]++
	}
	if twice || !maps.Equal(named, fixed) {
		s := r.since(start)
		return oneError(r.text, s, ErrNoteMismatch, "%q does not name each value the hash key fixes once", r.at(s))
	}
	return nil
}

// keyUnit reads a unit of the hash key clause, "the minute" or "both minutes",
// and returns it and how many values it names, or 0 if none comes next.
func (r *reader) keyUnit() (unit string, n int) {
	unit, plural := r.next(1), false
	if r.next(0) == "both" {
		unit, plural = strings.TrimSuffix(unit, "s"), true
	}
	if !isKeyUnit(unit) || plural != (r.next(1) == unit+"s") || !plural && r.next(0) != wordThe {
		return "", 0
	}
	r.pos += 2
	if plural {
		return unit, 2
	}
	return unit, 1
}

// isKeyUnit reports whether unit names the fields of H items.
func isKeyUnit(unit string) bool { return slices.Contains(slices.Collect(maps.Values(keyUnits)), unit) }

// hashClause returns the kind of a clause about fixed values, and what reads
// it: a late choice of a fixed value, "either minute 0 or between minutes 50
// and 59", the hash key clause, or a time whose runs are counted, "4 runs in
// every hour, 15 minutes apart, starting from a fixed minute". It returns nil
// for another clause.
func (r *reader) hashClause() (kind clauseKind, read func() error) {
	switch {
	case r.isHashKey():
		return clauseHashKey, r.hashKey
	case r.next(0) == wordEither:
		return clauseAlts, r.lateAlts
	case r.isCounted():
		return clauseTime, r.counted
	}
	return "", nil
}

// fixedParts reads what follows "at" when a fixed second or minute leads: "a
// fixed minute past the hour", "a fixed second within a minute". It reports
// true if the hours follow "past" or "the top of".
func (r *reader) fixedParts(ts *timeSet) (bool, error) {
	if r.next(2) == unitMinute {
		if err := r.fixedInto(ts, placeMinute); err != nil {
			return false, err
		}
		return r.take("past"), nil
	}
	if err := r.fixedInto(ts, placeSecond); err != nil {
		return false, err
	}
	switch {
	case r.next(0) == "at" && r.isClock(1): // H8
		r.pos++
		return false, r.fixedClocks(ts)
	case r.isFixed(4) && r.take("at", wordThe, "top", "of"): // H24
		ts.minutes = []int{0}
		return true, nil
	case r.next(0) == wordAnd && r.isFixed(1): // H12
		if r.next(3) != unitMinute {
			return false, r.unexpected()
		}
		r.pos++
		return false, r.fixedInto(ts, placeMinute)
	case r.take("past", wordThe, "top", "of"):
		ts.minutes = []int{0}
		return true, nil
	}
	return false, r.minuteJoin(ts)
}

// fixedClocks reads the clock times after a fixed second, "9:30 am and 5:30
// pm", as its minute and hours. They have one minute and no seconds.
func (r *reader) fixedClocks(ts *timeSet) error {
	start, before := r.pos, len(r.clocks)
	if err := r.times(); err != nil {
		return err
	}
	clocks := r.clocks[before:] // times reads at least one
	minute := clocks[0].minute
	for _, c := range clocks {
		if c.minute != minute || c.second != 0 {
			s := r.since(start)
			return oneError(r.text, s, ErrNoCronForm,
				"%q has no cron spec beside a fixed second: the times need one minute and no seconds", r.at(s))
		}
		ts.hours = append(ts.hours, c.hour)
	}
	ts.minutes, ts.hours, r.clocks = []int{minute}, unique(ts.hours), nil
	return nil
}

// isStep is isStep for the field at place, which has no step if a value of it
// is fixed.
func (ts *timeSet) isStep(place, step int) bool {
	return len(ts.hashed[place]) == 0 && isStep(ts.lists()[place], step)
}
