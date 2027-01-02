package main

import (
	"bytes"
	"io"
	"os"
	"sync"
)

type scanResult struct {
	task *document
	err  error
}

// Read only the frontmatter for normal queries. Full content revisions
// are computed separately for the results actually returned to the client.
func scanOne(r *os.Root, t Target, full bool, buf []byte) (*document, error) {
	if full {
		return load(r, t)
	}
	f, e := r.Open(t.Path)
	if e != nil {
		return nil, e
	}
	defer f.Close()

	n, e := io.ReadFull(f, buf[:])
	if e != nil && e != io.ErrUnexpectedEOF && e != io.EOF {
		return nil, e
	}
	data := buf[:n]
	if !bytes.HasPrefix(data, []byte("---")) {
		return nil, note
	}
	i := bytes.Index(data, []byte("\n---\n"))
	if i >= 0 {
		data = data[:i+5]
	} else if n == len(buf) {
		return load(r, t)
	}
	info, e := f.Stat()
	if e != nil {
		return nil, e
	}
	return parse(t, string(data), info.ModTime())
}

// Keep results in directory order regardless of worker scheduling.
func scan(r *os.Root, vault string, paths []string, full bool, consume func(string, *document, error)) {
	const batch = 512
	for len(paths) > 0 {
		names := paths[:min(len(paths), batch)]
		paths = paths[len(names):]
		results := make([]scanResult, len(names))
		var wg sync.WaitGroup
		workers := min(len(names), 6)
		for start := 0; start < workers; start++ {
			wg.Go(func() {
				var buf [4096]byte
				for i := start; i < len(names); i += workers {
					results[i].task, results[i].err = scanOne(r, Target{vault, names[i]}, full, buf[:])
				}
			})
		}
		wg.Wait()
		for i, v := range results {
			consume(names[i], v.task, v.err)
		}
	}
}
