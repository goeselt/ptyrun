package main

import (
	"bytes"
	"io"
	"testing"
	"testing/iotest"
)

func TestNormalizer(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"empty", "", ""},
		{"no_cr", "hello\nworld\n", "hello\nworld\n"},
		{"crlf", "hello\r\nworld\r\n", "hello\nworld\n"},
		{"isolated_cr", "hello\rworld\r", "hello\nworld\n"},
		{"mixed", "a\r\nb\rc\n", "a\nb\nc\n"},
		{"consecutive_cr", "\r\r\r", ""},
		{"cr_at_end", "hello\r", "hello\n"},
		{"crlf_only", "\r\n", ""},
		{"cr_only", "\r", ""},
		{"lf_only", "\n", ""},
		{"no_newline", "hello", "hello"},
		// Empty-line suppression.
		{"empty_lines", "\n\n\n", ""},
		{"mixed_empty", "hello\n\nworld\n\n", "hello\nworld\n"},
		{"leading_empty", "\nhello\n", "hello\n"},
		{"trailing_empty", "hello\n\n", "hello\n"},
		{"between_empties", "\n\nhello\n\n\nworld\n\n", "hello\nworld\n"},
		{"skip_empty_no_trailing_lf", "hello\n\nworld", "hello\nworld"},
		{"crlf_empty_lines", "hello\r\n\r\nworld\r\n\r\n", "hello\nworld\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := NewNormalizer(bytes.NewReader([]byte(tt.input)))
			got, err := io.ReadAll(r)
			if err != nil {
				t.Fatalf("ReadAll: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNormalizerOneByteReader(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"crlf_boundaries", "a\r\nb\rc\nd\r", "a\nb\nc\nd\n"},
		{"empty_line_boundaries", "a\n\nb\n\n\nc\n", "a\nb\nc\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := NewNormalizer(iotest.OneByteReader(bytes.NewReader([]byte(tt.input))))
			got, err := io.ReadAll(r)
			if err != nil {
				t.Fatalf("ReadAll: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
