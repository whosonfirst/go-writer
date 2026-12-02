package writer

import (
	"context"
	"io"
	"log"

	"github.com/aaronland/go-roster/v2"
)

// Writer is an interface for writing data to multiple sources or targets.
type Writer interface {
	// Writer copies the contents of an `io.ReadSeeker` instance to a relative path.
	// The absolute path for the file is determined by the instance implementing the `Writer` interface.
	Write(context.Context, string, io.ReadSeeker) (int64, error)
	// WriterURI returns the absolute URI for an instance implementing the `Writer` interface.
	WriterURI(context.Context, string) string
	// Flush publishes any outstanding data. The details of if, how or where data is "published" is determined by individual implementations.
	Flush(context.Context) error
	// Close closes any underlying writing mechnisms for an instance implementing the `Writer` interface.
	Close(context.Context) error
	// SetLogger assigns a custom logger to a `Writer` instance
	SetLogger(context.Context, *log.Logger) error
}

// registry maps URI schemes to Writer initialization functions.
var registry = roster.NewRegistry[Writer]()

// WriterInitializationFunc is a function used to create a Writer from a URI.
type WriterInitializationFunc = roster.Factory[Writer]

// MustRegisterWriter is like RegisterWriter but panics if registration fails.
func MustRegisterWriter(ctx context.Context, scheme string, fn WriterInitializationFunc) {

	err := RegisterWriter(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterWriter registers 'fn' as the function used to create Writer instances for 'scheme'.
func RegisterWriter(ctx context.Context, scheme string, fn WriterInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewWriter returns a new Writer for 'uri', using the initialization function registered for its scheme.
func NewWriter(ctx context.Context, uri string) (Writer, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered writer schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
