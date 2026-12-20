package graph

import (
	"context"
	"net/http"
	"time"

	"example.com/gqlapp/bite1/graph/model"
	"github.com/vikstrous/dataloadgen"
)

type loaderKey struct{}

// WithLoader gives every request its own loader, which batches the author
// lookups of that request into one call.
func WithLoader(db *DB, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		loader := dataloadgen.NewLoader(
			func(ctx context.Context, bookIDs []string) ([]*model.Author, []error) {
				return db.AuthorsOf(bookIDs)
			},
			dataloadgen.WithWait(time.Millisecond),
		)
		ctx := context.WithValue(r.Context(), loaderKey{}, loader)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
