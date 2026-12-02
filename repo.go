package writer

import (
	"context"
	"fmt"
	"net/url"
	"path/filepath"
)

func init() {
	RegisterWriter(context.Background(), "repo", NewRepoWriter)
}

// NewRepoWriter is a convenience method to update 'uri' by appending a `data`
// directory to its path and changing its scheme to `fs://` before invoking
// NewWriter with the updated URI.
func NewRepoWriter(ctx context.Context, uri string) (Writer, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, err
	}

	root := filepath.Join(u.Path, "data")

	uri = fmt.Sprintf("fs://%s", root)
	return NewWriter(ctx, uri)
}
