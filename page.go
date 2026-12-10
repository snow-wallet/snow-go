package snow

import (
	"net/url"
	"strconv"
)

// Page asks for one page of a list. Every endpoint that lists things
// takes one.
type Page struct {
	// Limit is how many items to ask for. 0 leaves it to Snow.
	Limit int
	// Cursor is the cursor the page before came with. Empty asks for the
	// first page.
	Cursor string
}

// on is target with the page's query.
func (p Page) on(target string) string { return p.with(target, url.Values{}) }

// with is target with the page's query and a list's filters.
func (p Page) with(target string, q url.Values) string {
	if p.Limit != 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Cursor != "" {
		q.Set("cursor", p.Cursor)
	}
	if len(q) == 0 {
		return target
	}
	return target + "?" + q.Encode()
}
