// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"strings"
	"testing"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

// TestFixedDates verifies fixed and counted days and months, which the hash
// key picks.
func TestFixedDates(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser().WithHashKey("job"), []specTest{
		{"at midnight on a fixed day of the month; the hash key fixes the day", "0 0 H * *"},
		{"at midnight on a fixed day of the month between the 1st and 15th; the hash key fixes the day", "0 0 H(1-15) * *"},
		{"at midnight on a fixed day of the month between the 1st and 5th or the 25th and 31st; the hash key fixes the day", "0 0 H(25-5) * *"},
		{"at midnight on a fixed day of the month, either the 1st or between the 10th and 31st; the hash key fixes the day", "0 0 H(10-1) * *"},
		{"at midnight on a fixed day of the month, either between the 1st and 5th or on the 31st; the hash key fixes the day", "0 0 H(31-5) * *"},
		{"at midnight on the 1st and a fixed day of the month; the hash key fixes the day", "0 0 1,H * *"},
		{"at 9 am on a fixed day of the week between Friday and Monday; the hash key fixes the day", "0 9 * * H(5-1)"},
		{"at 9 am on Monday and a fixed day of the week; the hash key fixes the day", "0 9 * * 1,H"},
		{"at midnight on the 1st of the month in a fixed month between November and February; the hash key fixes the month", "0 0 1 H(11-2) *"},
		{"at midnight on the 1st of the month in January and a fixed month; the hash key fixes the month", "0 0 1 1,H *"},
		{"at midnight on a fixed day of the month in a fixed month; the hash key fixes the day and the month", "0 0 H H *"},
		{
			"at a fixed minute, either minute 0 or between minutes 50 and 59, past the hour on a fixed day of the month; " +
				"the hash key fixes the minute and the day", "H(50-0) * H * *",
		},
		{"at 9 am on 3 or 4 days in every week, 2 days apart, starting from a fixed day; the hash key fixes the day", "0 9 * * H/2"},
		{
			"at 9 am on 2 days in every week between Friday and Monday, 2 days apart, starting from a fixed day; the hash key fixes the day",
			"0 9 * * H(5-1)/2",
		},
		{"at midnight on 2 to 4 days in every month, 10 days apart, starting from a fixed day; the hash key fixes the day", "0 0 H/10 * *"},
		{
			"at midnight on 3 or 4 days in every month between days 1st and 24th or 29th and 31st, 7 days apart, starting from a fixed day; " +
				"the hash key fixes the day", "0 0 H(29-24)/7 * *",
		},
		{"at midnight on 1 or 2 days in months, 30 days apart, starting from a fixed day; the hash key fixes the day", "0 0 H/30 * *"},
		{"at midnight on 2 or 3 days of the month, 10 days apart, starting from a fixed day in February; the hash key fixes the day", "0 0 H/10 2 *"},
		{
			"at midnight on the 1st of the month in 4 months in every year, 3 months apart, starting from a fixed month; the hash key fixes the month",
			"0 0 1 H/3 *",
		},
		// counts of days and months are read, not checked
		{"at midnight on 5 days in every month, 10 days apart, starting from a fixed day", "0 0 H/10 * *"},
		// a late "either" after a choice of months and after a note
		{
			"at midnight on a fixed day of the month in February and April, either the 1st or between the 10th and 31st; the hash key fixes the day",
			"0 0 H(10-1) 2,4 *",
		},
		{
			"at minutes 0, 7, 14, … 56 past the hour on a fixed day of the month in years 2026, 2031, 2036, … 2056 " +
				"(every 7 minutes, starting over each hour; every 5 years), either between the 1st and 5th or on the 31st; the hash key fixes the day",
			"*/7 * H(31-5) * * 2026-2056/5",
		},
		// a late "either" after days of the week joined to the fixed day
		{
			"at 12 am on a fixed day of the month when it falls on Monday, either between the 1st and 5th or on the 31st; the hash key fixes the day",
			"0 0 H(31-5) * 1",
		},
		// an "either" right behind its day, closed by a comma
		{
			"at midnight on a fixed day of the month, either the 1st or between the 10th and 31st, in a fixed month; " +
				"the hash key fixes the day and the month", "0 0 H(10-1) H *",
		},
		// a range of the whole field is plain H; a week range ends as "Friday thru Sunday" does
		{"at midnight on a fixed day of the month between the 1st and 31st", "0 0 H * *"},
		{"at 9 am on a fixed day of the week between Friday and Sunday", "0 9 * * H(5-0)"},
		{"at 9 am on a fixed day of the week between Sunday and Saturday", "0 9 * * H"},
		{"at midnight on 1 or 2 days in every month between days 1st and 2nd or 31st, 2 days apart, starting from a fixed day", "0 0 H(31-2)/2 * *"},
		{
			"at midnight every day in 2 or 3 months in every year between December and October, 4 months apart, starting from a fixed month",
			"0 0 * H(12-10)/4 *",
		},
		{
			"at midnight on 3 days of the month, 10 days apart, starting from a fixed day in a fixed month between February and March in year 2028; " +
				"the hash key fixes the day and the month", "0 0 H/10 H(2-3) * 2028",
		},
		{
			"1 or 2 runs in every hour during the midnight hour, at a fixed minute and a fixed minute between minutes 0 and 29 " +
				"on a fixed day of the month; the hash key fixes both minutes and the day", "H,H(0-29) 0 H * *",
		},
	})
}

// TestFixedDateErrors verifies the errors for fixed and counted days and
// months.
func TestFixedDateErrors(t *testing.T) {
	t.Parallel()
	checkErrors(t, cron.FullParser().WithHashKey("job"), []errorTest{
		{"at midnight on a fixed day of the month between the 1st and 32nd", cron.ErrOutOfRange, "32nd"},
		// a late "either" without a unit word goes to the one fixed day of the
		// month without a range, which no other fixed date could be
		{"at midnight on the 1st of the month, either the 1st or between the 10th and 31st", human.ErrMisplacedWord, "either"},
		{
			"at midnight on a fixed day of the month between the 1st and 15th, either the 1st or between the 10th and 31st",
			human.ErrMisplacedWord, "either",
		},
		{
			"at midnight on a fixed day of the month when it falls on a fixed day of the week, either the 1st or between the 10th and 31st",
			human.ErrMisplacedWord, "either",
		},
		{"at midnight on a fixed day of the month in a fixed month, either the 1st or between the 10th and 31st", human.ErrMisplacedWord, "either"},
		// the two parts of a wrapped range are the two ends of the month
		{
			"at midnight on a fixed day of the month, either the 2nd or between the 10th and 31st", human.ErrNoCronForm,
			"either the 2nd or between the 10th and 31st",
		},
		{
			"at midnight on a fixed day of the month between the 1st and 5th or the 25th and 30th", human.ErrNoCronForm,
			"between the 1st and 5th or the 25th and 30th",
		},
		{
			"at midnight on 2 days in every month between days 2nd and 5th or 25th and 31st, 7 days apart, starting from a fixed day",
			human.ErrNoCronForm, "between days 2nd and 5th or 25th and 31st",
		},
		// the distance of a step
		{"at midnight on 2 days in every month, 0 days apart, starting from a fixed day", cron.ErrStepNotPositive, "0"},
		{"at midnight on 1 day in every month, 31 days apart, starting from a fixed day", cron.ErrOutOfRange, "31"},
		{"at 9 am on 1 day in every week, 7 days apart, starting from a fixed day", cron.ErrOutOfRange, "7"},
		{"at midnight on 2 days in every month, 10 days apart, starting from a fixed month", human.ErrMisplacedWord, "month"},
		// a fixed day is not among the days that a clause on short months names
		{"at midnight on a fixed day of the month; the 31st runs only in months that have one", human.ErrNoteMismatch, "the 31st"},
		// one plain value beside a fixed one, and no range
		{"at midnight on the 1st and 15th and a fixed day of the month", human.ErrMisplacedWord, "and"},
		{"at 9 am on Monday and a fixed day of the week between Friday and Sunday", human.ErrMisplacedWord, "between"},
		{"at midnight on a fixed day of the month in a fixed month; the hash key fixes the day", human.ErrNoteMismatch, "the hash key fixes the day"},
	})
	checkErrors(t, cron.FullParser(), []errorTest{
		{"at midnight on a fixed day of the month", cron.ErrHashKeyRequired, "a fixed day of the month"},
		{"at midnight on 2 days in every month, 10 days apart, starting from a fixed day", cron.ErrHashKeyRequired, "a fixed day"},
		{"at midnight on the 1st of the month in a fixed month", cron.ErrHashKeyRequired, "a fixed month"},
	})
}

// fixedJoins are fixed days of the month with days of the week, and fixed
// days of the week with days of the month. Each has the spec, or the kind of
// error, under the three parsers of TestJoinedDays.
var fixedJoins = []struct{ text, both, either, stepWildcard string }{
	{"at midnight on a fixed day of the month when it falls on a fixed day of the week; the hash key fixes both days", "0 0 H * H", noCronForm, noCronForm},
	{"at 12 am on a fixed day of the month or on any Monday; the hash key fixes the day", needsOption, "0 0 H * 1", "0 0 H * 1"},
	{
		"at midnight on the 1st of the month or on a fixed day of the week between Monday and Friday; the hash key fixes the day",
		needsOption, "0 0 1 * H(1-5)", "0 0 1 * H(1-5)",
	},
	{
		"at 12 am on the 1st of the month or on any Monday and a fixed day of the week; the hash key fixes the day",
		needsOption, "0 0 1 * 1,H", "0 0 1 * 1,H",
	},
	{"at midnight on a fixed day of the month when it falls on Monday", "0 0 H * 1", noCronForm, noCronForm},
	// a star step keeps the fixed day beside it
	{"at midnight on a fixed day of the month when it falls on Sunday", "0 0 H * 0", noCronForm, "0 0 H * */7"},
	{"at midnight on the 1st of the month when it falls on Sunday and a fixed day of the week", "0 0 1 * 0,H", noCronForm, "0 0 1 * */7,H"},
}

// TestFixedJoinedDays verifies fixed days joined with the other day field.
func TestFixedJoinedDays(t *testing.T) {
	t.Parallel()
	for _, tt := range fixedJoins {
		checkFixedJoined(t, 0, tt.text, tt.both)
		checkFixedJoined(t, cron.DowOrDom, tt.text, tt.either)
		checkFixedJoined(t, cron.DowOrDom|cron.StepWildcard, tt.text, tt.stepWildcard)
	}
}

// checkFixedJoined is checkJoined for a parser with the Hash option and a
// hash key. The words of an error end before the hash key clause.
func checkFixedJoined(t *testing.T, options cron.ParseOption, text, want string) {
	t.Helper()
	p := cron.MustNewParser(standardFields | cron.Extended | cron.Hash | options).WithHashKey("job")
	if want != needsOption && want != noCronForm {
		checkSpecs(t, p, []specTest{{text, want}})
		return
	}
	second := text[max(strings.Index(text, "when it falls on"), strings.Index(text, "or on")):]
	second, _, _ = strings.Cut(second, ";")
	checkErrors(t, p, []errorTest{{text, cron.ParseKindError(want), second}})
}
