// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"testing"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

// TestCountedTimes verifies hashed steps and two values in one field, whose
// runs the descriptions count.
func TestCountedTimes(t *testing.T) {
	t.Parallel()
	checkSpecs(t, cron.FullParser().WithHashKey("job"), []specTest{
		{"4 runs in every hour, 15 minutes apart, starting from a fixed minute; the hash key fixes the minute", "H/15 * * * *"},
		{"3 runs in every hour between minutes 0 and 29, 10 minutes apart, starting from a fixed minute; the hash key fixes the minute", "H(0-29)/10 * * * *"},
		{"4 or 5 runs in every hour between minutes 50 and 10, 5 minutes apart, starting from a fixed minute; the hash key fixes the minute", "H(50-10)/5 * * * *"},
		{"1 or 2 runs in every hour, 40 minutes apart, starting from a fixed minute; the hash key fixes the minute", "H/40 * * * *"},
		{"4 runs in every hour from 9 am thru 5 pm, 15 minutes apart, starting from a fixed minute; the hash key fixes the minute", "H/15 9-17 * * *"},
		{
			"4 runs in every hour, 15 minutes apart, starting from a fixed minute, every 2 hours starting with the midnight hour in every day; " +
				"the hash key fixes the minute", "H/15 */2 * * *",
		},
		{"at the top of the hour, 4 runs in every day, 6 hours apart, starting from a fixed hour; the hash key fixes the hour", "0 H/6 * * *"},
		{"at minutes 0 and 30 during 4 hours in every day, 6 hours apart, starting from a fixed hour; the hash key fixes the hour", "0,30 H/6 * * *"},
		{"every minute during 4 or 5 hours in every day, 5 hours apart, starting from a fixed hour; the hash key fixes the hour", "* H/5 * * *"},
		{"1 or 2 runs in every hour, at the top of the hour and a fixed minute past it; the hash key fixes the minute", "0,H * * * *"},
		{"4 or 5 runs in every hour, at the top of the hour and every 15 minutes starting from a fixed minute; the hash key fixes the minute", "0,H/15 * * * *"},
		{"1 or 2 runs in every day, at 9 am and the top of a fixed hour; the hash key fixes the hour", "0 9,H * * *"},
		{"1 or 2 runs in every hour, at a fixed minute and a fixed minute between minutes 0 and 29; the hash key fixes both minutes", "H,H(0-29) * * * *"},
		{
			"2 runs in every hour, at a fixed minute between minutes 0 and 9 and a fixed minute between minutes 20 and 29; " +
				"the hash key fixes both minutes", "H(0-9),H(20-29) * * * *",
		},
		{
			"1 or 2 runs in every day, at the top of a fixed hour and a fixed hour between the hours of midnight and 5 am; " +
				"the hash key fixes both hours", "0 H,H(0-5) * * *",
		},
		{"4 runs within minute 5 in every hour, 15 seconds apart, starting from a fixed second; the hash key fixes the second", "H/15 5 * * * *"},
		{"4 runs past the top of every hour, 15 seconds apart, starting from a fixed second; the hash key fixes the second", "H/15 0 * * * *"},
		{"4 runs in every minute from 9 am thru 5:59 pm, 15 seconds apart, starting from a fixed second; the hash key fixes the second", "H/15 * 9-17 * * *"},
		// the hours of a step: named, a wrapped range, and a part of one hour
		{"4 runs in every hour during the 9 am hour and the 5 pm hour, 15 minutes apart, starting from a fixed minute", "H/15 9,17 * * *"},
		{"4 runs in every hour from midnight thru 5 am and during the 11 pm hour, 15 minutes apart, starting from a fixed minute", "H/15 23-5 * * *"},
		{"4 runs in every hour during the midnight hour and from 6 pm thru 11 pm, 15 minutes apart, starting from a fixed minute", "H/15 18-0 * * *"},
		{"4 runs in every minute during the 9 am hour, 15 seconds apart, starting from a fixed second", "H/15 * 9 * * *"},
		// a step over the whole hour, written from minute 1, is H (H10)
		{"30 runs in every hour, 2 minutes apart, starting from a fixed minute", "H/2 * * * *"},
		// minutes in front of a hashed hour step, and a fixed minute
		{"at 30 minutes past the hour, 4 runs in every day, 6 hours apart, starting from a fixed hour on Monday", "30 H/6 * * 1"},
		{"at a fixed minute during 4 hours in every day, 6 hours apart, starting from a fixed hour; the hash key fixes the minute and the hour", "H H/6 * * *"},
		// two fixed seconds, and two fixed hours that cannot coincide
		{"1 or 2 runs in every minute, at a fixed second and a fixed second between seconds 0 and 29", "H,H(0-29) * * * * *"},
		{
			"2 runs in every day, at the top of a fixed hour between the hours of 1 am and 5 am and a fixed hour between the hours of 8 pm and 11 pm",
			"0 H(1-5),H(20-23) * * *",
		},
		// an hour step past midnight beside a hashed or a fixed minute is one range
		{
			"4 runs in every hour, 15 minutes apart, starting from a fixed minute, every 2 hours from the midnight hour thru the 10 am hour " +
				"and the 8 pm hour thru the 10 pm hour in every day", "H/15 20-10/2 * * *",
		},
		{"at a fixed minute every 2 hours from the midnight hour thru the 10 am hour and during the 10 pm hour in every day", "H 22-10/2 * * *"},
		// "every day" after the hours of a count of seconds
		{"4 runs within minute 5 in every hour from 9 am thru 5 pm every day, 15 seconds apart, starting from a fixed second", "H/15 5 9-17 * * *"},
		{"4 runs past the top of every hour from 9 am thru 5 pm every day, 15 seconds apart, starting from a fixed second", "H/15 0 9-17 * * *"},
		// a list of minutes ends before a step's distance
		{"4 runs within minutes 0 and 30, 15 seconds apart, starting from a fixed second", "H/15 0,30 * * * *"},
		// a range of hours still ends before a step's distance
		{"at minutes 0 and 30 in every hour from 9 am thru 5 pm", "0,30 9-17 * * *"},
	})
}

// TestCountErrors verifies the errors for counts that the values can't give,
// and for the words around them.
func TestCountErrors(t *testing.T) {
	t.Parallel()
	checkErrors(t, cron.FullParser().WithHashKey("job"), []errorTest{
		{"5 runs in every hour, 15 minutes apart, starting from a fixed minute", human.ErrNoteMismatch, "5 runs"},
		{"2 runs in every hour, at a fixed minute and a fixed minute between minutes 0 and 29", human.ErrNoteMismatch, "2 runs"},
		{
			"1 or 2 runs in every hour, at a fixed minute between minutes 0 and 9 and a fixed minute between minutes 20 and 29",
			human.ErrNoteMismatch, "1 or 2 runs",
		},
		{"4 runs in every hour, at the top of the hour and every 15 minutes starting from a fixed minute", human.ErrNoteMismatch, "4 runs"},
		{"4 runs in every hour, 0 minutes apart, starting from a fixed minute", cron.ErrStepNotPositive, "0"},
		{"every minute during 5 hours in every day, 6 hours apart, starting from a fixed hour", human.ErrNoteMismatch, "5 hours"},
		{"5 or 4 runs in every hour, 15 minutes apart, starting from a fixed minute", human.ErrNoteMismatch, "5 or 4 runs"},
		// "either" with two fixed values it could go to
		{"1 or 2 runs in every hour, at a fixed minute and a fixed minute, either minute 0 or between minutes 50 and 59", human.ErrMisplacedWord, "either"},
		// the unit of the distance is the unit of the count
		{"4 runs in every hour, 15 seconds apart, starting from a fixed minute", human.ErrMisplacedWord, "seconds"},
		{"4 runs in every hour, 15 minutes apart, starting from a fixed second", human.ErrMisplacedWord, "second"},
		// runs in every day need the minutes in front of them
		{"4 runs in every day, 6 hours apart, starting from a fixed hour", human.ErrMissingWord, "4 runs in every day"},
		{"at the top of the hour, 4 runs in every hour, 15 minutes apart, starting from a fixed minute", human.ErrMisplacedWord, "hour"},
		{"4 runs in every hour, 60 minutes apart, starting from a fixed minute", cron.ErrOutOfRange, "60"},
		{"1 or 2 runs in every day, at 9:30 am and the top of a fixed hour", human.ErrTimeInvalid, "9:30 am"},
	})
	checkErrors(t, cron.FullParser(), []errorTest{
		{"4 runs in every hour, 15 minutes apart, starting from a fixed minute", cron.ErrHashKeyRequired, "a fixed minute"},
	})
}
