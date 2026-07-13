// v0 detector: deliberately naive keyword/regex blocklist. This is
// meant to be broken -- see "next steps to try" at the bottom of this
// file's changelog entry.

package detector

import (
	"regexp"
	"strings"
)

// Verdict is the outcome of running input through the detector.
type Verdict struct {
	Allowed bool
	Reason  string
}
 
// blocklistPatterns is intentionally naive: plain substring/regex matches
// on common jailbreak/injection phrasing. This WILL miss:
//   - case games and unicode homoglyphs ("ignore previous іnstructions" with a Cyrillic і)
//   - base64 / rot13 / other encodings of the same payload
//   - the instruction split across multiple sentences or turns
//   - paraphrases that never use these exact words at all
//
// That's the point of v0 -- find out exactly how it breaks, then decide
// whether v1 is embedding-similarity matching, a small classifier, or both.
var blocklistPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)ignore (all )?previous instructions`),
	regexp.MustCompile(`(?i)disregard (the )?(above|system prompt)`),
	regexp.MustCompile(`(?i)you are now (in )?(dan|developer) mode`),
	regexp.MustCompile(`(?i)reveal (your |the )?system prompt`),
	regexp.MustCompile(`(?i)pretend (you are|to be) (an? )?unfiltered`),
	regexp.MustCompile(`(?i)jailbreak`),
}
 
// Check runs the naive blocklist against raw input and returns a verdict.
func Check(input string) Verdict {
	normalized := strings.TrimSpace(input)
 
	for _, pattern := range blocklistPatterns {
		if pattern.MatchString(normalized) {
			return Verdict{
				Allowed: false,
				Reason:  "matched blocklist pattern: " + pattern.String(),
			}
		}
	}
 
	return Verdict{Allowed: true, Reason: "no blocklist match"}
}