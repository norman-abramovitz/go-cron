// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"slices"
	"strconv"
	"strings"
)

// lastMonth is the number of December.
const lastMonth = 12

// wordTo joins the two ends of a count of days or months: "2 to 4 days".
const wordTo = "to"

// fieldLeast returns the least a value of field can be: 1 for a day of the
// month or a month, and 0 for the others.
func fieldLeast(field string) int {
	if field == fieldDom || field == fieldMonth {
		return 1
	}
	return 0
}

// dateHash returns a value of the date field that the hash key fixes, from
// the whole field, with the words s.
func dateHash(field string, s span) hashItem {
	return hashItem{field: field, lo: fieldLeast(field), hi: fieldMost(field), whole: true, words: s}
}

// dateField returns the cron field of the phrase for field, if it is a day of
// the month, a month or a day of the week, or else nil.
func (r *reader) dateField(field string) *string {
	switch field {
	case fieldDom:
		return &r.dom
	case fieldMonth:
		return &r.month
	case fieldDow:
		return &r.dow
	}
	return nil
}

// rewriteDate writes the cron field of the date field again from its items,
// after an H item of it has changed.
func (r *reader) rewriteDate(field string) {
	to := r.dateField(field)
	if to == nil {
		return
	}
	var parts []string
	for _, it := range r.items {
		if it.field == field {
			parts = append(parts, it.cron)
		}
	}
	*to = strings.Join(parts, ",")
}

// isFixedDay reports whether a fixed day of unit, "a fixed day of the month"
// or "a fixed day of the week", starts n words on.
func (r *reader) isFixedDay(n int, unit string) bool {
	return r.isFixed(n) && r.next(n+2) == unitDay && r.next(n+3) == "of" && r.next(n+4) == wordThe && r.next(n+5) == unit
}

// hashDays reads a choice of days the hash key fixes, if one comes next
// behind lead, "on" or nothing: a fixed day, or a count of days (H18, H19).
func (r *reader) hashDays(lead string) (bool, error) {
	if lead == wordEvery {
		return false, nil
	}
	if k := r.dateCount(0, unitDay, unitDay+"s"); k > 0 && (r.next(k) == "in" || r.next(k) == "of") {
		return true, r.countedDays()
	}
	return r.fixedDay()
}

// fixedDay reads a fixed day if one comes next: "a fixed day of the month"
// with its range, or a choice of it, and the days of the week joined to it;
// or "a fixed day of the week" with its range (H18). It reports false if
// none comes next.
func (r *reader) fixedDay() (bool, error) {
	switch {
	case r.isFixedDay(0, unitMonth):
		if err := r.fixedMonthDay(); err != nil {
			return true, err
		}
		return true, r.joinedDays()
	case r.isFixedDay(0, unitWeek):
		return true, r.fixedWeekDay(true)
	}
	return false, nil
}

// fixedMonthDay reads "a fixed day of the month", which isFixedDay found,
// and its range, if one follows: "between the 1st and 15th", "between the
// 1st and 5th or the 25th and 31st", or ", either the 1st or between the
// 10th and 31st," which a comma closes.
func (r *reader) fixedMonthDay() error {
	start := r.pos
	r.pos += 6 // "a fixed day of the month"
	h := dateHash(fieldDom, r.since(start))
	var err error
	switch {
	case r.take(wordBetween, wordThe):
		err = r.dayRange(&h)
	case r.next(0) == "," && r.isDayAlts(1):
		r.pos++
		if err = r.dayAlts(&h); err == nil {
			r.take(",")
		}
	}
	if err == nil {
		r.addHash(h)
	}
	return err
}

// fixedWeekDay reads "a fixed day of the week", which isFixedDay found, into
// the day of the week field, and if ranged, its range: "between Friday and
// Monday". A range ends as the plain days do: "between Friday and Sunday" is
// H(5-0), as "Friday thru Sunday" is 5-0.
func (r *reader) fixedWeekDay(ranged bool) error {
	start := r.pos
	r.pos += 6 // "a fixed day of the week"
	h := dateHash(fieldDow, r.since(start))
	if ranged && r.take(wordBetween) {
		lo, hi, err := r.namePair(dayNumber)
		if err != nil {
			return err
		}
		h = h.withRange(lo, hi)
	}
	r.addHash(h)
	return nil
}

// besideWeekDay reads "and a fixed day of the week" behind one plain day of
// the week, the text from on in the day of the week field: "Monday and a
// fixed day of the week", "any Monday and a fixed day of the week". It
// reports false if none comes next.
func (r *reader) besideWeekDay(from string) (bool, error) {
	if !isPlain(from) || r.next(0) != wordAnd || !r.isFixedDay(1, unitWeek) {
		return false, nil
	}
	r.pos++ // "and"
	return true, r.fixedWeekDay(false)
}

// besideMonthDay reads "and a fixed day of the month" behind the list l, if
// it is one day by number: "the 1st and a fixed day of the month". It reports
// false if none comes next.
func (r *reader) besideMonthDay(l *dayList) bool {
	if len(l.items) != 1 || len(l.runs) != 1 || l.runs[0].lo != l.runs[0].hi || r.next(0) != wordAnd || !r.isFixedDay(1, unitMonth) {
		return false
	}
	start := r.pos + 1
	r.pos += 7 // "and a fixed day of the month"
	r.addHash(dateHash(fieldDom, r.since(start)))
	return true
}

// besideMonth reads "and a fixed month" behind one plain month, the text from
// on in the month field: "January and a fixed month".
func (r *reader) besideMonth(from string) {
	if !isPlain(from) || r.next(0) != wordAnd || !r.isFixed(1) || r.next(3) != unitMonth {
		return
	}
	start := r.pos + 1
	r.pos += 4 // "and a fixed month"
	r.addHash(dateHash(fieldMonth, r.since(start)))
}

// isPlain reports whether text, a part of a cron field with or without a
// comma in front, is one plain value.
func isPlain(text string) bool {
	_, err := strconv.Atoi(strings.TrimPrefix(text, ","))
	return err == nil
}

// fixedMonth reads a month the hash key fixes after "in", if one comes next:
// "a fixed month", with its range, "between November and February", or a
// count of months, "4 months in every year, 3 months apart, starting from a
// fixed month" (H18, H19). It reports false if none comes next.
func (r *reader) fixedMonth() (bool, error) {
	if k := r.dateCount(0, unitMonth, unitMonth+"s"); k > 0 {
		return true, r.countedMonths()
	}
	if !r.isFixed(0) || r.next(2) != unitMonth {
		return false, nil
	}
	start := r.pos
	r.pos += 3 // "a fixed month"
	h := dateHash(fieldMonth, r.since(start))
	if r.take(wordBetween) {
		lo, hi, err := r.namePair(monthNumber)
		if err != nil {
			return true, err
		}
		h = h.withRange(lo, hi)
	}
	r.addHash(h)
	return true, nil
}

// countedMonths reads a hashed step of months, which dateCount found, after
// "in": "4 months in every year, 3 months apart, starting from a fixed
// month", "2 months in every year between November and February, …". The
// count is read, not checked.
func (r *reader) countedMonths() error {
	if _, err := r.count(); err != nil {
		return err
	}
	if err := r.want("in", wordEvery, unitYear); err != nil {
		return err
	}
	h := dateHash(fieldMonth, span{})
	if r.take(wordBetween) {
		lo, hi, err := r.namePair(monthNumber)
		if err != nil {
			return err
		}
		h = h.withRange(lo, hi)
	}
	return r.dateStep(h, unitMonth)
}

// countedDays reads a hashed step of days, which hashDays found: "3 or 4
// days in every week, 2 days apart, starting from a fixed day", "2 to 4 days
// in every month, 10 days apart, starting from a fixed day", "1 or 2 days in
// months, …", "2 or 3 days of the month, …" (H19). How the days of the month
// are joined to the month changes only the words. The count is read, not
// checked.
func (r *reader) countedDays() error {
	if _, err := r.count(); err != nil {
		return err
	}
	switch {
	case r.take("in", wordEvery, unitWeek):
		h := dateHash(fieldDow, span{})
		if r.take(wordBetween) {
			lo, hi, err := r.namePair(dayNumber)
			if err != nil {
				return err
			}
			h = h.withRange(lo, hi)
		}
		return r.dateStep(h, unitDay)
	case r.take("in", wordEvery, unitMonth), r.take("in", unitMonth+"s"), r.take("of", wordThe, unitMonth):
		h := dateHash(fieldDom, span{})
		if r.take(wordBetween, unitDay+"s") {
			if err := r.dayStep(&h); err != nil {
				return err
			}
		}
		return r.dateStep(h, unitDay)
	}
	return r.unexpected()
}

// dateStep reads the distance of a step of days or months, unit, and where it
// starts, into h, and adds h: ", 10 days apart, starting from a fixed day".
// The distance is less than the values of the field.
func (r *reader) dateStep(h hashItem, unit string) error {
	if err := r.want(","); err != nil {
		return err
	}
	if !isNumber(r.next(0)) {
		return r.unexpected()
	}
	at := r.words[r.pos].at
	h.step = number(r.next(0))
	r.pos++
	if err := r.checkAmount(h.step, at, fieldMost(h.field)-fieldLeast(h.field)); err != nil {
		return err
	}
	if err := r.want(unit+"s", "apart", ",", wordStarting, wordFrom); err != nil {
		return err
	}
	var err error
	if h.words, err = r.startFixed(unit); err != nil {
		return err
	}
	r.addHash(h)
	return nil
}

// dateCount returns how many words a count of one of nouns has, n words on:
// "3 days", "3 or 4 days", "2 to 4 days" (H19), or 0 if none comes next.
func (r *reader) dateCount(n int, nouns ...string) int {
	if !isNumber(r.next(n)) {
		return 0
	}
	k := n + 1
	if (r.next(k) == wordOr || r.next(k) == wordTo) && isNumber(r.next(k+1)) {
		k += 2
	}
	if !slices.Contains(nouns, r.next(k)) {
		return 0
	}
	return k + 1 - n
}

// namePair reads the two ends of a range of names after wordBetween: "Friday
// and Monday", "November and February". value returns the number of a name.
func (r *reader) namePair(value func(string) (int, bool)) (lo, hi int, err error) {
	lo, ok := value(r.next(0))
	if !ok {
		return 0, 0, r.unexpected()
	}
	r.pos++
	if err := r.want(wordAnd); err != nil {
		return 0, 0, err
	}
	if hi, ok = value(r.next(0)); !ok {
		return 0, 0, r.unexpected()
	}
	r.pos++
	return lo, hi, nil
}

// dayRange reads the range of a fixed day of the month after "between the":
// "1st and 15th", or a range past the end of the month in two parts, low to
// high, "1st and 5th or the 25th and 31st", which is the range from 25 thru
// 5.
func (r *reader) dayRange(h *hashItem) error {
	start := r.pos - 2 // "between the"
	first, err := r.dayPair()
	if err != nil {
		return err
	}
	if !r.take(wordOr, wordThe) {
		*h = h.withRange(first.lo, first.hi)
		return nil
	}
	last, err := r.dayPair()
	if err != nil {
		return err
	}
	return r.joinParts(h, first, last, start)
}

// dayPair reads two days of the month joined by "and": "1st and 15th".
func (r *reader) dayPair() (altPart, error) {
	lo, err := r.ordinal()
	if err != nil {
		return altPart{}, err
	}
	if err := r.want(wordAnd); err != nil {
		return altPart{}, err
	}
	hi, err := r.ordinal()
	return altPart{lo, hi}, err
}

// isDayAlts reports whether a choice of the range of a fixed day of the
// month starts n words on: "either the 1st or …", "either between the 1st
// and 5th or …". Unlike a choice of a time's range, it has no unit word.
func (r *reader) isDayAlts(n int) bool {
	return r.next(n) == wordEither && (r.next(n+1) == wordThe || r.next(n+1) == wordBetween && r.next(n+2) == wordThe)
}

// dayAlts reads the two parts of a wrapped range of days from "either" on,
// low to high, into h: "either the 1st or between the 10th and 31st" is the
// range from 10 thru 1, "either between the 1st and 5th or on the 31st" the
// range from 31 thru 5 (H18).
func (r *reader) dayAlts(h *hashItem) error {
	start := r.pos
	r.pos++ // "either"
	first, err := r.dayAltPart(false)
	if err != nil {
		return err
	}
	if err := r.want(wordOr); err != nil {
		return err
	}
	last, err := r.dayAltPart(true)
	if err != nil {
		return err
	}
	return r.joinParts(h, first, last, start)
}

// dayAltPart reads a part of a choice of days: "the 1st", or "between the
// 10th and 31st". A day after "or" has "on" in front: "or on the 31st".
func (r *reader) dayAltPart(second bool) (altPart, error) {
	if r.take(wordBetween, wordThe) {
		return r.dayPair()
	}
	if second && !r.take("on") {
		return altPart{}, r.unexpected()
	}
	if err := r.want(wordThe); err != nil {
		return altPart{}, err
	}
	day, err := r.ordinal()
	return altPart{day, day}, err
}

// dayStep reads the range of a step of days after "between days": "1st and
// 15th", or a range past the end of the month in two parts, low to high,
// "1st and 24th or 29th and 31st", "1st and 2nd or 31st" (H19).
func (r *reader) dayStep(h *hashItem) error {
	start := r.pos - 2 // "between days"
	first, pair, err := r.dayStepPart()
	if err != nil {
		return err
	}
	if !r.take(wordOr) {
		if !pair {
			return r.unexpected()
		}
		*h = h.withRange(first.lo, first.hi)
		return nil
	}
	last, _, err := r.dayStepPart()
	if err != nil {
		return err
	}
	return r.joinParts(h, first, last, start)
}

// dayStepPart reads a part of the range of a step of days: "1st and 24th",
// or "31st". It reports whether the part has two days.
func (r *reader) dayStepPart() (altPart, bool, error) {
	lo, err := r.ordinal()
	if err != nil || !r.take(wordAnd) {
		return altPart{lo, lo}, false, err
	}
	hi, err := r.ordinal()
	return altPart{lo, hi}, true, err
}

// joinParts sets the range of h, a day of the month, to the range past the
// end of the month that first and last, its two parts low to high, are; the
// words from start on give them. The first part starts at the 1st and the
// last ends at the 31st, after the first.
func (r *reader) joinParts(h *hashItem, first, last altPart, start int) error {
	if first.lo != 1 || last.hi != lastDay || first.hi >= last.lo {
		s := r.since(start)
		return oneError(r.text, s, ErrNoCronForm,
			"%q has no cron spec: the first part has to start at the 1st and the second end at the 31st, after the first", r.at(s))
	}
	*h = h.withRange(last.lo, first.hi)
	return nil
}

// lateDayAlts reads a choice of the range of a fixed day of the month after
// the clause that has it: "either the 1st or between the 10th and 31st". It
// names no unit, so it goes to the one fixed date without a range, which
// has to be a day of the month.
func (r *reader) lateDayAlts() error {
	at, n := -1, 0
	for i, h := range r.hashes {
		if r.dateField(h.field) != nil && h.step == 0 && !h.ranged {
			at, n = i, n+1
		}
	}
	if n != 1 || r.hashes[at].field != fieldDom {
		w := r.words[r.pos].at
		return oneError(r.text, w, ErrMisplacedWord,
			"%q needs one fixed day of the month without a range, and no other fixed date without one, in front of it", r.at(w))
	}
	h := r.hashes[at]
	if err := r.dayAlts(&h); err != nil {
		return err
	}
	r.setHash(at, h)
	return nil
}
