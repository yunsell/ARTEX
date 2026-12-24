package report

import (
	"strings"
	"sync/atomic"

	"github.com/Autumn-27/artex/db"
)

// The language of the document frame: headings, labels and fixed sentences. What
// an agent or the target wrote is never translated here. English is the source
// text and the key, so a string without a translation stays readable.
var activeText atomic.Pointer[map[string]string]

// SetLanguage selects the frame language ("ko", or "" / "en" for English) for
// every report and export rendered afterwards. It reports whether lang is known;
// an unknown one selects English.
func SetLanguage(lang string) bool {
	switch base, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(lang)), "-"); base {
	case "ko":
		activeText.Store(&koText)
		return true
	case "", "en":
		activeText.Store(nil)
		return true
	}
	activeText.Store(nil)
	return false
}

// tr returns s in the selected language, or s itself when it has no translation.
func tr(s string) string {
	if m := activeText.Load(); m != nil {
		if v, ok := (*m)[s]; ok {
			return v
		}
	}
	return s
}

// trValue translates a stored enum value (severity, triage status, report stage,
// asset type). A value outside the known set is printed as it is stored.
func trValue(s string) string {
	if activeText.Load() == nil {
		return s
	}
	key := "value:" + strings.ToLower(strings.TrimSpace(s))
	if v := tr(key); v != key {
		return v
	}
	return s
}

// coverageCaveat rebuilds the caveat of an incomplete run in the selected
// language; its English text has the state inside the sentence.
func coverageCaveat(c *db.CoverageCompleteness) string {
	if activeText.Load() == nil || c.Complete {
		return tr(c.Caveat)
	}
	return strings.Replace(tr(incompleteCaveat), "{state}", trValue(c.State), 1)
}

const incompleteCaveat = "Incomplete scan ({state}): the absence of a finding does not mean the target is clean; unexamined classes and open gaps were not covered."

// coverageGap renders a gap with its kind in the selected language.
func coverageGap(g db.CoverageGap) string {
	g.Kind = trValue(g.Kind)
	return g.String()
}
