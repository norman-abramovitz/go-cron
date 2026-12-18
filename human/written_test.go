// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"testing"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

// TestWrittenNotes checks that an interval with a note on how it was written
// reads as the interval, not as the duration in the note.
func TestWrittenNotes(t *testing.T) {
	checkSpecs(t, minEvery(0), []specTest{
		{"every 1m from when scheduling started (written as 30s, rounded up to the 1m minimum)", "@every_start 1m"},
		{"every 15m from Unix epoch (written as 30s, rounded up to the 15m minimum)", "@every_aligned 15m"},
		{"every 2s from when scheduling started (written as 500ms, rounded up to the 1.5s minimum)", "@every_start 2s"},
		{"every 1s from when scheduling started (written as 1.5s, cut to whole seconds)", "@every_start 1s"},
		{"every 1s from when scheduling started (written as 01.s.1s, cut to whole seconds)", "@every_start 1s"},
		{"every 2s from when scheduling started (written as 1.7s, rounded up to whole seconds)", "@every_start 2s"},
		{"every 1s from when scheduling started (written as -1h, rounded up to whole seconds)", "@every_start 1s"},
		{"from when scheduling started every 1m (written as 30s, rounded up to the 1m minimum)", "@every_start 1m"},
	})
}

func TestWrittenNoteErrors(t *testing.T) {
	checkErrors(t, minEvery(0), []errorTest{
		{"every 5m from when scheduling started (written as 30s, rounded up to the 1m minimum)", human.ErrNoteMismatch, "written as 30s, rounded up to the 1m minimum"},
		{"every 1m from when scheduling started (written as 90s, rounded up to the 1m minimum)", human.ErrNoteMismatch, "written as 90s, rounded up to the 1m minimum"},
		{"every 2s from when scheduling started (written as 1.7s, cut to whole seconds)", human.ErrNoteMismatch, "written as 1.7s, cut to whole seconds"},
		{"every 1s from when scheduling started (written as 1s, cut to whole seconds)", human.ErrNoteMismatch, "written as 1s, cut to whole seconds"},
		{"every 1s from when scheduling started (written as 500ms, rounded up to whole seconds)", human.ErrNoteMismatch, "written as 500ms, rounded up to whole seconds"},
		{"every 1m from when scheduling started (written as 90s, cut to whole seconds)", human.ErrNoteMismatch, "written as 90s, cut to whole seconds"},
		{"every 2m from when scheduling started (written as 2m, rounded up to the 1m minimum)", human.ErrNoteMismatch, "written as 2m, rounded up to the 1m minimum"},
		{"every 5m from when scheduling started (written as -1h, rounded up to whole seconds)", human.ErrNoteMismatch, "written as -1h, rounded up to whole seconds"},
		{"every 2s from when scheduling started (written as 2s, rounded up to whole seconds)", human.ErrNoteMismatch, "written as 2s, rounded up to whole seconds"},
		{"at minutes 0 and 30 past the hour (written as 30m, cut to whole seconds)", human.ErrMisplacedWord, "written as 30m, cut to whole seconds"},
		{"every 2 days (written as 30s, cut to whole seconds)", human.ErrMisplacedWord, "written as 30s, cut to whole seconds"},
		{"every 1m from when scheduling started (written as soon, cut to whole seconds)", human.ErrUnknownWord, "soon"},
		{"every 1m from when scheduling started (written as 30s, rounded up to the 1m)", human.ErrMisplacedWord, ")"},
		{"every 1m from when scheduling started (written as 30s", human.ErrMissingWord, "30s"},
		{"every 1s from when scheduling started (written as 1.5s, cut to whole seconds", human.ErrMissingWord, "seconds"},
		{"every 1m from when scheduling started (written as 1m, rounded up to the 30M minimum)", human.ErrUnknownWord, "30M"},
		{"every 1s from when scheduling started (written as 1.5s, cut to whole seconds) (written as 1.5s, cut to whole seconds)", human.ErrMisplacedWord, "("},
		{"every 5m from Unix epoch (every 5 minutes)", human.ErrMisplacedWord, "("},
	})
	// The note doesn't lift the parser's minimum.
	checkErrors(t, cron.FullParser(), []errorTest{
		{"every 500ms from Unix epoch (written as 1ms, rounded up to the 500ms minimum)", cron.ErrIntervalTooShort, "every 500ms"},
	})
}
