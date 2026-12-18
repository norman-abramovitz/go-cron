// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human_test

import (
	"testing"

	cron "github.com/netresearch/go-cron"
	"github.com/netresearch/go-cron/human"
)

func TestTriggered(t *testing.T) {
	checkSpecs(t, cron.FullParser(), []specTest{
		{"only when triggered", "@triggered"},
		{"Only when triggered", "@triggered"},
		{"only when triggered, Berlin time", "CRON_TZ=Europe/Berlin @triggered"},
	})
	sched, err := human.New(cron.FullParser()).Parse(en("only when triggered"))
	if err != nil || !cron.IsTriggered(sched) {
		t.Errorf("Parse = %v, %v, want a triggered schedule", sched, err)
	}
}

func TestTriggeredErrors(t *testing.T) {
	checkErrors(t, cron.FullParser(), []errorTest{
		{"only when triggered on Monday", human.ErrMisplacedWord, "on Monday"},
		{"at 9 am, only when triggered", human.ErrMisplacedWord, "at 9 am"},
		{"every 5 minutes only when triggered", human.ErrMisplacedWord, "every 5 minutes"},
		{"at 9 am only when triggered on Monday", human.ErrMisplacedWord, "at 9 am"},
		{"only when triggered every 500ms", human.ErrMisplacedWord, "every 500ms"},
		{"only when triggered, only when triggered", human.ErrMisplacedWord, "only when triggered"},
		{"only when", human.ErrMissingWord, "when"},
		{"only on Monday", human.ErrMisplacedWord, "on"},
	})
	checkErrors(t, cron.MustNewParser(standardFields), []errorTest{
		{"only when triggered", cron.ErrOptionRequired, "only when triggered"},
	})
}
