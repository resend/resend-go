package resend

import (
	"context"
	"iter"
)

// defaultListAllLimit is the page size ListAll uses when the caller does not set one.
const defaultListAllLimit = 100

// listAll returns an iterator that walks every page of a cursor-paginated list endpoint.
// It requests pages of `limit` items (100 by default) and passes the id of the last item
// of each page as `after`, until the API reports has_more=false.
// If a request fails, the error is yielded once and iteration stops.
func listAll[T any](
	ctx context.Context,
	limit *int,
	fetch func(ctx context.Context, opts *ListOptions) (data []T, hasMore bool, err error),
	id func(T) string,
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		pageSize := defaultListAllLimit
		if limit != nil {
			pageSize = *limit
		}
		opts := &ListOptions{Limit: &pageSize}

		for {
			data, hasMore, err := fetch(ctx, opts)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, item := range data {
				if !yield(item, nil) {
					return
				}
			}
			if !hasMore || len(data) == 0 {
				return
			}
			after := id(data[len(data)-1])
			opts = &ListOptions{Limit: &pageSize, After: &after}
		}
	}
}

// listAllLimit returns the Limit of options, or nil when options is nil.
func listAllLimit(options *ListOptions) *int {
	if options == nil {
		return nil
	}
	return options.Limit
}
