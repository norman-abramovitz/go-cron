// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT

package cron

import (
	"errors"
	"slices"
	"testing"
)

// namesParser is a NamedParser that records the name each spec came with.
type namesParser struct {
	Parser
	names *[]string
}

func (p namesParser) Parse(spec string) (Schedule, error) {
	*p.names = append(*p.names, "")
	return p.Parser.Parse(spec)
}

func (p namesParser) ParseNamed(spec, name string) (Schedule, error) {
	*p.names = append(*p.names, name)
	return p.ParseWithHashKey(spec, name)
}

// TestNamedParser verifies that a custom parser gets the name of every named
// job, also one whose spec has no H expression: a text in English names its
// fixed values in words that do not start with H.
func TestNamedParser(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		spec, name, want string
	}{
		{spec: "H * * * *", name: "job-a", want: "job-a"},
		{spec: "H * * * *"},
		{spec: "0 * * * *", name: "job-a", want: "job-a"},
		{spec: "0 * * * *"},
	} {
		var names []string
		c := New(WithParser(namesParser{hashParser().WithHashKey("key"), &names}))
		if _, err := c.AddFunc(tt.spec, func() {}, WithName(tt.name)); err != nil {
			t.Fatal(err)
		}
		if want := []string{tt.want}; !slices.Equal(names, want) {
			t.Errorf("%q, name %q: parsed with names %q, want %q", tt.spec, tt.name, names, want)
		}
	}
}

// TestNamedParserEmbedsParser verifies that Parser has no ParseNamed, so a type
// that embeds it is not a NamedParser by promotion.
func TestNamedParserEmbedsParser(t *testing.T) {
	t.Parallel()
	for _, p := range []any{Parser{}, &Parser{}} {
		if _, ok := p.(NamedParser); ok {
			t.Errorf("%T is a NamedParser", p)
		}
	}
}

// keyErrorParser is a NamedParser whose Parse reports a missing key in its own
// ParseError, as a parser from another package would.
type keyErrorParser struct{ Parser }

func (p keyErrorParser) Parse(spec string) (Schedule, error) {
	if _, err := p.Parser.Parse(spec); err != nil {
		return nil, &ParseErrors{{Spec: spec, Kind: ErrHashKeyRequired, Err: errors.New("needs a key")}}
	}
	return p.Parser.Parse(spec)
}

func (p keyErrorParser) ParseNamed(spec, name string) (Schedule, error) {
	return p.ParseWithHashKey(spec, name)
}

// TestNamedParserValidateSpec verifies that ValidateSpec retries a spec that
// needs a key through ParseNamed, with a stand-in name, also when the parser
// reports the missing key in its own error.
func TestNamedParserValidateSpec(t *testing.T) {
	t.Parallel()
	var names []string
	c := New(WithParser(namesParser{hashParser(), &names}))
	if err := c.ValidateSpec("H * * * *"); err != nil {
		t.Errorf("NamedParser without a key: %v", err)
	}
	if want := []string{"", "validate"}; !slices.Equal(names, want) {
		t.Errorf("parsed with names %q, want %q", names, want)
	}
	c = New(WithParser(keyErrorParser{hashParser()}))
	if err := c.ValidateSpec("H * * * *"); err != nil {
		t.Errorf("NamedParser with its own key error: %v", err)
	}
}

// TestNamedParserUpdates verifies that the methods that add or update a named
// entry give its name to a NamedParser, with and without an H expression.
func TestNamedParserUpdates(t *testing.T) {
	t.Parallel()
	for _, spec := range []string{"H 9 * * *", "0 9 * * *"} {
		var names []string
		c := New(WithParser(namesParser{hashParser(), &names}))
		id, err := c.UpsertJob(spec, FuncJob(func() {}), WithName("job-a"))
		if err != nil {
			t.Fatal(err)
		}
		w := NewWorkflow("wf")
		w.StepFunc("job-c", spec, func() {})
		for _, err := range []error{
			c.UpdateJobByName("job-a", spec),
			c.UpdateJob(id, spec),
			c.UpdateEntryJob(id, spec, FuncJob(func() {})),
			c.UpdateEntryJobByName("job-a", spec, FuncJob(func() {})),
			errOf(c.DrainAndUpsertJob(spec, FuncJob(func() {}), WithName("job-a"))),
			errOf(c.AddOnceFunc(spec, func() {}, WithName("job-b"))),
			c.AddWorkflow(w),
		} {
			if err != nil {
				t.Fatal(err)
			}
		}
		want := []string{"job-a", "job-a", "job-a", "job-a", "job-a", "job-a", "job-b", "job-c", "job-c"}
		if !slices.Equal(names, want) {
			t.Errorf("%q: parsed with names %q, want %q", spec, names, want)
		}
	}
}

// errOf returns the error of a call that returns a value and an error.
func errOf[T any](_ T, err error) error { return err }
