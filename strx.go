// Package strx is a set of small helpers to reduce visual noise. Zero dependencies.
package strx

import (
	"cmp"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ##### Types and constraints #####

// MatchMode tells IsLike how to compare.
type MatchMode uint8

// Match modes.
const (
	MatchExact MatchMode = iota
	MatchPrefix
	MatchContains
	MatchGlob
)

// Integer is any int or uint, named types included.
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// ##### String functions (empty, blank, and trimmed) #####

// IsEmpty is haystack == "".
func IsEmpty(haystack string) bool { return haystack == "" }

// IsNotEmpty is haystack != "".
func IsNotEmpty(haystack string) bool { return haystack != "" }

// IsBlank is strings.TrimSpace(haystack) == "".
func IsBlank(haystack string) bool { return strings.TrimSpace(haystack) == "" }

// IsNotBlank is !IsBlank(haystack).
func IsNotBlank(haystack string) bool { return !IsBlank(haystack) }

// IsTrimmed is strings.TrimSpace(haystack) == haystack.
func IsTrimmed(haystack string) bool { return strings.TrimSpace(haystack) == haystack }

// ##### String functions (variadic) #####

// AreAllEmpty is true when every string is "". Also true with none.
func AreAllEmpty(haystacks ...string) bool {
	return !slices.ContainsFunc(haystacks, IsNotEmpty)
}

// AreAllBlank is true when every string is blank. Also true with none.
func AreAllBlank(haystacks ...string) bool {
	return !slices.ContainsFunc(haystacks, IsNotBlank)
}

// AreAllEmptyOrAllPresent is true when every string is empty or none are empty.
func AreAllEmptyOrAllPresent(haystacks ...string) bool {
	return AreAllEmpty(haystacks...) || !HasAnyEmpty(haystacks...)
}

// HasAnyEmpty is true when at least one string is "".
func HasAnyEmpty(haystacks ...string) bool {
	return slices.ContainsFunc(haystacks, IsEmpty)
}

// HasAnyBlank is true when at least one string is blank.
func HasAnyBlank(haystacks ...string) bool {
	return slices.ContainsFunc(haystacks, IsBlank)
}

// ##### Padding functions #####

// PadRight pads s on the right with pad until its rune length reaches width.
// If s is already at least width runes or pad is empty, s is returned unchanged.
func PadRight(s string, width int, pad string) string {
	return padString(s, width, pad, true)
}

// PadLeft pads s on the left with pad until its rune length reaches width.
// If s is already at least width runes or pad is empty, s is returned unchanged.
func PadLeft(s string, width int, pad string) string {
	return padString(s, width, pad, false)
}

// PadBoth pads text on both sides until its rune length reaches width.
// When the missing width is odd, the extra character goes on the right.
func PadBoth(text string, width int, pad string) string {
	length := utf8.RuneCountInString(text)

	if length >= width || IsEmpty(pad) {
		return text
	}

	return PadRight(PadLeft(text, length+(width-length)/2, pad), width, pad)
}

func padString(s string, width int, pad string, right bool) string {
	if pad == "" || width <= 0 {
		return s
	}
	cur := utf8.RuneCountInString(s)
	if cur >= width {
		return s
	}
	missing := width - cur
	padRunes := utf8.RuneCountInString(pad)
	if padRunes == 0 {
		return s
	}
	repeats := (missing + padRunes - 1) / padRunes
	filler := strings.Repeat(pad, repeats)
	fillerRunes := []rune(filler)
	filler = string(fillerRunes[:missing])
	if right {
		return s + filler
	}
	return filler + s
}

// ##### Slice and membership functions #####

// HasElements is len(haystack) > 0.
func HasElements[T any](haystack []T) bool { return len(haystack) > 0 }

// IsEmptySlice reports whether haystack has no elements.
func IsEmptySlice[T any](haystack []T) bool { return len(haystack) == 0 }

// IsOneOf is slices.Contains, with the needle first.
func IsOneOf[T comparable](needle T, haystack ...T) bool {
	return slices.Contains(haystack, needle)
}

// IsNotOneOf is !IsOneOf(needle, haystack...).
func IsNotOneOf[T comparable](needle T, haystack ...T) bool {
	return !IsOneOf(needle, haystack...)
}

// AreAllEqual is true when everything in haystack equals needle. Also true with none.
func AreAllEqual[T comparable](needle T, haystack ...T) bool {
	return !slices.ContainsFunc(haystack, func(v T) bool { return v != needle })
}

// ##### Comparison and range functions #####

// IsLike is true when haystack matches any needle using mode.
// Bad globs and unknown modes never match.
func IsLike(haystack string, mode MatchMode, needles ...string) bool {
	return slices.ContainsFunc(needles, func(needle string) bool {
		switch mode {
		case MatchExact:
			return haystack == needle
		case MatchPrefix:
			return strings.HasPrefix(haystack, needle)
		case MatchContains:
			return strings.Contains(haystack, needle)
		case MatchGlob:
			matched, err := path.Match(needle, haystack)
			return err == nil && matched
		default:
			return false
		}
	})
}

// IsBetween is lo <= needle && needle <= hi.
func IsBetween[T Integer](needle, lo, hi T) bool {
	return needle >= lo && needle <= hi
}

// ##### Boolean functions #####

// IsAnyTrue is true when at least one value is true.
func IsAnyTrue(haystack ...bool) bool { return slices.Contains(haystack, true) }

// AreAllTrue is true when every value is true. Also true with none.
func AreAllTrue(haystacks ...bool) bool {
	return !slices.Contains(haystacks, false)
}

// AreAllFalse is true when every value is false. Also true with none.
func AreAllFalse(haystacks ...bool) bool { return !IsAnyTrue(haystacks...) }

// ##### Replacement functions #####

// ReplaceIfEmpty returns replacement when IsEmpty(value) is true.
func ReplaceIfEmpty(value, replacement string) string {
	if IsEmpty(value) {
		return replacement
	}
	return value
}

// ReplaceIfNotEmpty returns replacement when IsNotEmpty(value) is true.
func ReplaceIfNotEmpty(value, replacement string) string {
	if IsNotEmpty(value) {
		return replacement
	}
	return value
}

// ReplaceIfBlank returns replacement when IsBlank(value) is true.
func ReplaceIfBlank(value, replacement string) string {
	if IsBlank(value) {
		return replacement
	}
	return value
}

// ReplaceIfNotBlank returns replacement when IsBlank(value) is false.
func ReplaceIfNotBlank(value, replacement string) string {
	if IsNotBlank(value) {
		return replacement
	}
	return value
}

// ReplaceIfHasElements returns replacement when HasElements(haystack) is true.
// Returns the same slice, not a copy: editing it edits the original.
func ReplaceIfHasElements[T any](haystack, replacement []T) []T {
	if HasElements(haystack) {
		return replacement
	}
	return haystack
}

// ReplaceIfNoElements returns replacement when HasElements(haystack) is false.
// Returns the same slice, not a copy: editing it edits the original.
func ReplaceIfNoElements[T any](haystack, replacement []T) []T {
	if !HasElements(haystack) {
		return replacement
	}
	return haystack
}

// ##### Conditional functions #####

// IfElse returns whenTrue if condition is true, or otherwise if not.
// Both result arguments are evaluated eagerly.
func IfElse[T any](condition bool, whenTrue, otherwise T) T {
	if condition {
		return whenTrue
	}
	return otherwise
}

// IfEmptyElse returns whenEmpty if value is empty, or otherwise if not.
// Both result arguments are evaluated eagerly.
func IfEmptyElse[T any](value string, whenEmpty, otherwise T) T {
	if IsEmpty(value) {
		return whenEmpty
	}
	return otherwise
}

// IfNotEmptyElse returns whenNotEmpty if value is not empty, or otherwise if it is.
// Both result arguments are evaluated eagerly.
func IfNotEmptyElse[T any](value string, whenNotEmpty, otherwise T) T {
	if IsNotEmpty(value) {
		return whenNotEmpty
	}
	return otherwise
}

// IfBlankElse returns whenBlank if value is blank, or otherwise if not.
// Both result arguments are evaluated eagerly.
func IfBlankElse[T any](value string, whenBlank, otherwise T) T {
	if IsBlank(value) {
		return whenBlank
	}
	return otherwise
}

// IfNotBlankElse returns whenNotBlank if value is not blank, or otherwise if it is.
// Both result arguments are evaluated eagerly.
func IfNotBlankElse[T any](value string, whenNotBlank, otherwise T) T {
	if IsNotBlank(value) {
		return whenNotBlank
	}
	return otherwise
}

// IfHasElementsElse returns whenHasElements if haystack has elements, or otherwise if not.
// Both result arguments are evaluated eagerly.
func IfHasElementsElse[E, T any](haystack []E, whenHasElements, otherwise T) T {
	if HasElements(haystack) {
		return whenHasElements
	}
	return otherwise
}

// IfNoElementsElse returns whenNoElements if haystack has no elements, or otherwise if it does.
// Both result arguments are evaluated eagerly.
func IfNoElementsElse[E, T any](haystack []E, whenNoElements, otherwise T) T {
	if !HasElements(haystack) {
		return whenNoElements
	}
	return otherwise
}

// IfStrContains returns whenContains when haystack contains substr, or otherwise if not.
// Both result arguments are evaluated eagerly, so prefer cheap values (scalars, small
// structs, or already-built values) rather than allocations like append or clones.
func IfStrContains[T any](haystack, substr string, whenContains, otherwise T) T {
	if strings.Contains(haystack, substr) {
		return whenContains
	}
	return otherwise
}

// ##### Other string functions #####

// FixStrBlanks trims s and turns every run of whitespace (spaces, tabs, newlines) into a single space.
func FixStrBlanks(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// CharToEmpty returns "" if text is exactly char, or text otherwise.
func CharToEmpty(text string, char rune) string {
	if text == string(char) {
		return ""
	}
	return text
}

// SplitList splits text on separators, or on commas and whitespace if none are given.
// Items are trimmed and empty ones dropped.
func SplitList(text string, separators ...rune) []string {
	isSeparator := func(r rune) bool {
		if len(separators) == 0 {
			return r == ',' || unicode.IsSpace(r)
		}
		return slices.Contains(separators, r)
	}

	var out []string
	for _, item := range strings.FieldsFunc(text, isSeparator) {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

// SplitUnique is SplitList without repeated items.
func SplitUnique(text string, separators ...rune) []string {
	var out []string
	for _, item := range SplitList(text, separators...) {
		if !slices.Contains(out, item) {
			out = append(out, item)
		}
	}
	return out
}

// StrSplit splits text into pieces of at most width runes.
func StrSplit(text string, width int) []string {
	if width < 1 {
		return []string{text}
	}

	runes := []rune(text)
	var out []string

	for len(runes) > width {
		out = append(out, string(runes[:width]))
		runes = runes[width:]
	}

	return append(out, string(runes))
}

// WordWrap splits text into lines of at most width runes, preserving
// whole words when possible and splitting words longer than width.
func WordWrap(text string, width int) []string {
	if width < 1 {
		return []string{text}
	}

	var out []string
	var line string

	for _, word := range strings.Fields(text) {
		if IsNotEmpty(line) {
			if utf8.RuneCountInString(line)+1+utf8.RuneCountInString(word) <= width {
				line += " " + word
				continue
			}

			out = append(out, line)
		}

		parts := StrSplit(word, width)
		out = append(out, parts[:len(parts)-1]...)
		line = parts[len(parts)-1]
	}

	return append(out, line)
}

// Truncate returns the first width runes of text, or text itself if it is not longer.
func Truncate(text string, width int) string {
	if utf8.RuneCountInString(text) <= width {
		return text
	}
	return string([]rune(text)[:max(width, 0)])
}

// TruncateBytes returns at most limit bytes of text, never ending in half a character.
// When it cuts, any invalid UTF-8 is removed too.
func TruncateBytes(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	return strings.ToValidUTF8(text[:max(limit, 0)], "")
}

// JoinInts joins values as decimal numbers, with separator between them.
func JoinInts(values []int, separator string) string {
	texts := make([]string, len(values))
	for i, value := range values {
		texts[i] = strconv.Itoa(value)
	}
	return strings.Join(texts, separator)
}

// FirstElement returns the first element of haystack, or the zero value if it has none.
func FirstElement[T any](haystack []T) T {
	if !HasElements(haystack) {
		var zero T
		return zero
	}
	return haystack[0]
}

// LastElement returns the last element of haystack, or the zero value if it has none.
func LastElement[T any](haystack []T) T {
	if !HasElements(haystack) {
		var zero T
		return zero
	}
	return haystack[len(haystack)-1]
}

// TrimLineEndings removes trailing \r and \n characters from s.
func TrimLineEndings(s string) string {
	return strings.TrimRight(s, "\r\n")
}

// ##### Versions comparing functions #####

// NormalizeVersion writes a version with "." as its only separator and without
// leading zeros: "010_04_1" is "10.4.1". It keeps how many numbers it has ("10.0"
// is not "10"), and does not check it (see IsValidVersion).
func NormalizeVersion(version string) string {
	segments := strings.Split(strings.ReplaceAll(version, "_", "."), ".")
	for i, segment := range segments {
		if isNumber(segment) {
			segments[i] = ReplaceIfEmpty(strings.TrimLeft(segment, "0"), "0")
		}
	}
	return strings.Join(segments, ".")
}

// isNumber is true for one or more ASCII digits.
func isNumber(text string) bool {
	return IsNotEmpty(text) && IsEmpty(strings.Trim(text, "0123456789"))
}

// IsValidVersion tells whether version is one or more groups of ASCII digits
// separated by "." or "_".
func IsValidVersion(version string) bool {
	for segment := range strings.SplitSeq(NormalizeVersion(version), ".") {
		if !isNumber(segment) {
			return false
		}
	}
	return true
}

// GetMajorVersion is the first number of a valid version. ok is false when the
// version is not valid or its major does not fit in an int.
func GetMajorVersion(version string) (major int, ok bool) {
	if !IsValidVersion(version) {
		return 0, false
	}
	first, _, _ := strings.Cut(NormalizeVersion(version), ".")
	major, err := strconv.Atoi(first)
	if err != nil {
		return 0, false
	}
	return major, true
}

// CompareVersions compares two versions number by number and returns -1, 0 or
// +1. Missing numbers count as zero ("17" equals "17.0"), and numbers can have
// any length. Check the versions with IsValidVersion first: for other texts the
// order means nothing.
func CompareVersions(a, b string) int {
	a, b = NormalizeVersion(a), NormalizeVersion(b)
	for a != "" || b != "" {
		var x, y string
		x, a, _ = strings.Cut(a, ".")
		y, b, _ = strings.Cut(b, ".")
		x, y = ReplaceIfEmpty(x, "0"), ReplaceIfEmpty(y, "0")
		if c := cmp.Or(cmp.Compare(len(x), len(y)), strings.Compare(x, y)); c != 0 {
			return c
		}
	}
	return 0
}

// IsVersionAtMost tells whether version is not newer than limit, looking only
// at as many numbers as limit has: "9.4" is at most "9", and "10.15" is not at
// most "10.14". It is false when either of them is not valid.
func IsVersionAtMost(version, limit string) bool {
	if !IsValidVersion(version) || !IsValidVersion(limit) {
		return false
	}
	version, limit = NormalizeVersion(version), NormalizeVersion(limit)
	parts := strings.Split(version, ".")
	count := min(len(parts), strings.Count(limit, ".")+1)
	return CompareVersions(strings.Join(parts[:count], "."), limit) <= 0
}
