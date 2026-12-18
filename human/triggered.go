// Copyright (c) 2025-2026 Lufox Digital GmbH
// SPDX-License-Identifier: MIT.

package human

// triggeredSpec is the cron spec for a job that runs only when it is triggered.
const triggeredSpec = "@triggered"

// triggered reads "only when triggered".
func (r *reader) triggered() error {
	start := r.pos
	if err := r.want("only", "when", "triggered"); err != nil {
		return err
	}
	r.items = append(r.items, item{cron: triggeredSpec, words: r.since(start)})
	return nil
}

// checkTriggered returns an error for the first clause beside "only when
// triggered". A time zone is none, as it has no effect there.
func (r *reader) checkTriggered() error {
	words, ok := r.clauses[clauseTriggered]
	if !ok {
		return nil
	}
	var first span
	for kind, s := range r.clauses {
		if kind != clauseTriggered && kind != clauseZone && (first.n == 0 || s.off < first.off) {
			first = s
		}
	}
	if first.n == 0 {
		return nil
	}
	return oneError(r.text, first, ErrMisplacedWord, "%q does not go with %q", r.at(first), r.at(words))
}
