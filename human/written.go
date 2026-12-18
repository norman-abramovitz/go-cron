// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

import (
	"time"

	cron "github.com/netresearch/go-cron"
)

// written is a note on an interval that does not run as it was written: "(written
// as 30s, rounded up to the 1m minimum)".
type written struct {
	duration time.Duration // as it was written
	how      rounding
	least    time.Duration // the minimum, for upToLeast
	words    span          // without the parentheses
}

// rounding is how the parser changes an interval.
type rounding int

const (
	cutToSeconds rounding = iota
	upToSeconds
	upToLeast
)

// isWrittenNote reports whether a note on how an interval was written comes next.
func (r *reader) isWrittenNote() bool { return r.next(0) == "(" && r.next(1) == "written" }

// writtenNote reads the note that isWrittenNote found. checkInterval checks it
// once the interval is known.
func (r *reader) writtenNote() error {
	r.pos++ // the parenthesis
	start := r.pos
	r.pos++
	if err := r.want("as"); err != nil {
		return err
	}
	d, err := r.noteDuration()
	if err != nil {
		return err
	}
	w := &written{duration: d}
	if err := r.want(","); err != nil {
		return err
	}
	if err := r.rounding(w); err != nil {
		return err
	}
	w.words = r.since(start)
	r.written = w
	return r.want(")")
}

// rounding reads how the interval of the note w was changed.
func (r *reader) rounding(w *written) error {
	if r.take("cut") {
		w.how = cutToSeconds
		return r.want("to", "whole", "seconds")
	}
	if err := r.want("rounded", "up", "to"); err != nil {
		return err
	}
	if !r.take(wordThe) {
		w.how = upToSeconds
		return r.want("whole", "seconds")
	}
	w.how = upToLeast
	var err error
	if w.least, err = r.noteDuration(); err != nil {
		return err
	}
	return r.want("minimum")
}

// noteDuration reads a duration of a note, which can be any that a cron spec
// takes, such as 0s or -1h.
func (r *reader) noteDuration() (time.Duration, error) {
	if r.pos >= len(r.words) {
		return 0, r.unexpected()
	}
	d, err := time.ParseDuration(r.at(r.words[r.pos].at)) // as it is written: M is not m
	if err != nil {
		return 0, r.unexpected()
	}
	r.pos++
	return d, nil
}

// fits reports whether an interval written as w says runs as every. It rounds as
// the parser does.
func (w *written) fits(every time.Duration) bool {
	switch {
	case w.how == cutToSeconds:
		return every < w.duration && cron.EveryWithMin(w.duration, 0).Delay == every
	case w.how == upToLeast:
		return w.duration < w.least && cron.EveryWithMin(w.duration, w.least).Delay == every
	case w.duration <= 0: // it runs every second
		return every == time.Second
	default: // a minimum with a part of a second, such as 1.5s, rounds 1.7s up
		return every > w.duration && cron.EveryWithMin(w.duration, w.duration).Delay == every
	}
}
