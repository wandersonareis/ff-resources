package contentvalidation

// Text is a key/value payload reduced to its key multiset. Repetitions are
// meaningful and count by occurrence, matching the ZTR identity used by the
// editor.
type Text struct {
	Keys []string
}

// TextReport is the result of comparing an artifact's keys against the target
// ZTR keys.
type TextReport struct {
	Present     int
	Missing     int // target keys not covered by the candidate
	Extra       int // candidate keys without a target occurrence
	MissingKeys []string
	ExtraKeys   []string
	// Compatible is true when at least one key matched, or when both sides are
	// empty. Zero matches against a non-empty target is incompatible.
	Compatible bool
}

// CompareText compares target (the validated ZTR) against candidate (the
// imported text/imagem key set) by key occurrence.
func CompareText(target, candidate Text) TextReport {
	remaining := make(map[string]int, len(target.Keys))
	for _, k := range target.Keys {
		remaining[k]++
	}

	out := TextReport{Compatible: true}
	for _, k := range candidate.Keys {
		if remaining[k] > 0 {
			remaining[k]--
			out.Present++
			continue
		}
		out.Extra++
		if len(out.ExtraKeys) < 20 {
			out.ExtraKeys = append(out.ExtraKeys, k)
		}
	}

	seen := make(map[string]bool, len(target.Keys))
	for _, k := range target.Keys {
		if seen[k] {
			continue
		}
		seen[k] = true
		if n := remaining[k]; n > 0 {
			out.Missing += n
			if len(out.MissingKeys) < 20 {
				out.MissingKeys = append(out.MissingKeys, k)
			}
		}
	}

	if out.Present == 0 {
		out.Compatible = len(target.Keys) == 0 && len(candidate.Keys) == 0
	}
	return out
}
