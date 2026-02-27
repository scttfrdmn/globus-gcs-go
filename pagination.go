package gcs

import (
	"context"
	"strconv"
	"net/url"
)

// PageFetcher is a function that fetches a single page of results.
// marker is empty for the first page; subsequent pages use the marker
// returned by the previous call.
type PageFetcher[T any] func(ctx context.Context, marker string) (*ResultEnvelope[T], error)

// Pager iterates over paginated GCS API results.
// Use the NewXxxPager methods on [Client] to obtain a Pager.
type Pager[T any] struct {
	fetcher PageFetcher[T]
	marker  string
	hasNext bool
	started bool
}

// NewPager creates a Pager from a PageFetcher function.
func NewPager[T any](fetcher PageFetcher[T]) *Pager[T] {
	return &Pager[T]{
		fetcher: fetcher,
		hasNext: true,
	}
}

// HasNext reports whether there are more pages to fetch.
// Returns true before the first call to Next.
func (p *Pager[T]) HasNext() bool {
	return !p.started || p.hasNext
}

// Next fetches the next page of results.
// Returns an empty slice and nil error on the last page.
func (p *Pager[T]) Next(ctx context.Context) ([]T, error) {
	p.started = true
	result, err := p.fetcher(ctx, p.marker)
	if err != nil {
		return nil, err
	}
	p.hasNext = result.HasNextPage
	if result.Marker != nil {
		p.marker = *result.Marker
	}
	return result.Data, nil
}

// Collect fetches all pages from pager and returns the combined results.
func Collect[T any](ctx context.Context, pager *Pager[T]) ([]T, error) {
	var all []T
	for pager.HasNext() {
		items, err := pager.Next(ctx)
		if err != nil {
			return all, err
		}
		all = append(all, items...)
	}
	return all, nil
}

// applyListOptions adds pagination query parameters from opts to q.
func applyListOptions(q url.Values, opts *ListOptions) {
	if opts == nil {
		return
	}
	if opts.PageSize > 0 {
		q.Set("page_size", strconv.Itoa(opts.PageSize))
	}
	if opts.Marker != "" {
		q.Set("marker", opts.Marker)
	}
}
