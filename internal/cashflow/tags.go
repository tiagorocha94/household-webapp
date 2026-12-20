package cashflow

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/tiagorocha94/household-webapp/internal/apperr"
)

const (
	// MaxTags is the most tags one movement can have.
	MaxTags = 3
	// MaxTagLength is the longest a tag can be, in characters.
	MaxTagLength = 24
	// tagSeparator joins the tags of a movement in the CSV file. It cannot be
	// part of a tag.
	tagSeparator = "|"
)

// NormalizeTags checks the tags of a movement and returns them as they are
// stored: trimmed, with runs of spaces made one, in lower case, without
// repeats and in alphabetical order, so the same tags always come out the
// same. "Holiday" and "holiday" are one tag.
//
// It fails with a bad-request error for an empty tag, a tag longer than
// MaxTagLength, a tag with a comma, a "|" or a control character in it, and
// more than MaxTags different tags. Nothing is shortened or dropped: a device
// that sends too many is told so.
func NormalizeTags(tags []string) ([]string, error) {
	out := make([]string, 0, len(tags))
	for _, raw := range tags {
		tag := strings.ToLower(strings.Join(strings.Fields(raw), " "))
		if tag == "" {
			return nil, fmt.Errorf("a tag cannot be empty: %w", apperr.ErrBadRequest)
		}
		if utf8.RuneCountInString(tag) > MaxTagLength {
			return nil, fmt.Errorf("tag %q is longer than %d characters: %w", tag, MaxTagLength, apperr.ErrBadRequest)
		}
		if strings.ContainsFunc(tag, func(r rune) bool {
			return r == ',' || r == '|' || unicode.IsControl(r)
		}) {
			return nil, fmt.Errorf("tag %q has a comma, a | or a control character: %w", tag, apperr.ErrBadRequest)
		}
		if !slices.Contains(out, tag) {
			out = append(out, tag)
		}
	}
	if len(out) > MaxTags {
		return nil, fmt.Errorf("a movement has at most %d tags, got %d: %w", MaxTags, len(out), apperr.ErrBadRequest)
	}
	slices.Sort(out)
	return out, nil
}

// JoinTags writes tags as one CSV cell: "holiday|kids". No tags is an empty cell.
func JoinTags(tags []string) string { return strings.Join(tags, tagSeparator) }

// SplitTags reads a CSV cell written by JoinTags, or the tags the database
// concatenates with the same separator, and returns the tags in alphabetical
// order. It does not check them (see NormalizeTags). An empty cell is no tags.
func SplitTags(cell string) []string {
	if strings.TrimSpace(cell) == "" {
		return nil
	}
	tags := strings.Split(cell, tagSeparator)
	slices.Sort(tags)
	return tags
}
