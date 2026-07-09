package main

import "io"

// Normalizer is an io.Reader wrapper that normalizes line endings and suppresses empty lines.
// It replaces \r\n sequences and isolated \r bytes with \n, then drops lines that contain only a newline character.
type Normalizer struct {
	r      io.Reader
	pendCR bool   // previous read ended with \r
	prevLF bool   // last emitted byte was \n (or start of stream)
	buf    []byte // normalized bytes not yet delivered to caller
	rerr   error  // saved error from the underlying reader
}

// NewNormalizer returns a Normalizer that reads from r.
func NewNormalizer(r io.Reader) *Normalizer {
	return &Normalizer{r: r, prevLF: true}
}

// Read implements io.Reader.  Returned bytes have all \r\n and isolated \r replaced with \n, and empty lines removed.
func (n *Normalizer) Read(p []byte) (int, error) {
	for len(n.buf) == 0 {
		if n.rerr != nil {
			return 0, n.rerr
		}
		n.fill(len(p))
	}
	nn := copy(p, n.buf)
	n.buf = n.buf[nn:]
	return nn, nil
}

// fill reads a chunk from the underlying reader and stores normalized bytes in n.buf.
func (n *Normalizer) fill(size int) {
	if size <= 0 {
		size = 512
	}
	tmp := make([]byte, size)
	nr, err := n.r.Read(tmp)

	out := make([]byte, 0, nr+1)
	for _, b := range tmp[:nr] {
		switch {
		case n.pendCR && b == '\n':
			// \r\n - emit single \n.
			n.pendCR = false
			out = append(out, '\n')
		case n.pendCR:
			// Isolated \r - emit \n, then handle current byte.
			n.pendCR = false
			out = append(out, '\n')
			if b == '\r' {
				n.pendCR = true
			} else {
				out = append(out, b)
			}
		case b == '\r':
			n.pendCR = true
		default:
			out = append(out, b)
		}
	}

	if err != nil && n.pendCR {
		n.pendCR = false
		out = append(out, '\n')
	}

	// Suppress empty lines: drop \n when the previous byte was also \n
	// (or at the start of the stream, tracked via prevLF).
	j := 0
	for _, b := range out {
		if b == '\n' && n.prevLF {
			continue
		}
		n.prevLF = (b == '\n')
		out[j] = b
		j++
	}

	n.buf = out[:j]
	if err != nil {
		n.rerr = err
	}
}
