// Package count counts the lines, words and bytes in text, the way wc does.
package count

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
)

// Stats is the result of counting one input, or several added together.
type Stats struct {
	Lines, Words, Bytes int
}

// Add returns the sum of s and o.
func (s Stats) Add(o Stats) Stats {
	return Stats{s.Lines + o.Lines, s.Words + o.Words, s.Bytes + o.Bytes}
}

// Reader counts everything r produces, up to end of input. A last line with
// no newline on the end still counts as a line.
func Reader(r io.Reader) (Stats, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return Stats{}, fmt.Errorf("count: read: %w", err)
	}
	lines := bytes.Count(data, []byte("\n"))
	if len(data) > 0 && data[len(data)-1] != '\n' {
		lines++
	}
	return Stats{Lines: lines, Words: len(bytes.Fields(data)), Bytes: len(data)}, nil
}

// Files counts every file in paths, all at the same time, and returns the
// total. A file that cannot be read is left out of the total; the rest are
// still counted, and the errors come back joined into one.
func Files(paths []string) (Stats, error) {
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex // guards total and errs
		total Stats
		errs  []error
	)
	for _, path := range paths {
		wg.Go(func() {
			s, err := file(path)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, err)
				return
			}
			total = total.Add(s)
		})
	}
	wg.Wait()
	return total, errors.Join(errs...)
}

func file(path string) (Stats, error) {
	f, err := os.Open(path)
	if err != nil {
		return Stats{}, fmt.Errorf("count: %w", err)
	}
	s, err := Reader(f)
	// We only read from f, so a failed Close is rare. It is still an error,
	// and it should not vanish.
	if cerr := f.Close(); cerr != nil {
		err = errors.Join(err, cerr)
	}
	return s, err
}
