// Package ai provides reusable AI infrastructure capabilities.
package ai

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// Extract extracts text from supported office and text formats. PDF extraction
// uses Poppler's pdftotext binary, which is installed in the API image.
func Extract(ctx context.Context, filename string, data []byte) (string, error) {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".txt", ".md", ".csv":
		if !utf8.Valid(data) {
			return "", errors.New("text file is not valid UTF-8")
		}
		return string(data), nil
	case ".docx", ".xlsx":
		return ExtractOOXML(data)
	case ".pdf":
		bin, err := exec.LookPath("pdftotext")
		if err != nil {
			return "", errors.New("pdftotext is not installed in API container")
		}
		cmd := exec.CommandContext(ctx, bin, "-layout", "-", "-")
		cmd.Stdin = bytes.NewReader(data)
		var out, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &limitedWriter{buffer: &out, limit: 2 << 20}, &stderr
		if err := cmd.Run(); err != nil {
			msg := strings.TrimSpace(stderr.String())
			if len(msg) > 240 {
				msg = msg[:240]
			}
			if msg == "" {
				msg = "output exceeded the 2 MiB extraction limit or the PDF is invalid"
			}
			return "", fmt.Errorf("PDF extraction failed: %s", msg)
		}
		return out.String(), nil
	default:
		return "", fmt.Errorf("unsupported document format %q", filepath.Ext(filename))
	}
}

// ExtractOOXML extracts Word document text and Excel worksheet/shared strings.
func ExtractOOXML(data []byte) (string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("invalid Office document: %w", err)
	}
	var b strings.Builder
	files := 0
	for _, f := range zr.File {
		name := strings.ToLower(f.Name)
		if !(strings.HasPrefix(name, "word/") || strings.HasPrefix(name, "xl/worksheets/") || name == "xl/sharedstrings.xml") || !strings.HasSuffix(name, ".xml") {
			continue
		}
		files++
		if files > 300 {
			return "", errors.New("office document contains too many XML parts")
		}
		if f.UncompressedSize64 > 8<<20 {
			return "", errors.New("office XML part exceeds extraction limit")
		}
		r, err := f.Open()
		if err != nil {
			return "", err
		}
		dec := xml.NewDecoder(io.LimitReader(r, 8<<20))
		for {
			tok, e := dec.Token()
			if e == io.EOF {
				break
			}
			if e != nil {
				_ = r.Close()
				return "", fmt.Errorf("parse Office XML: %w", e)
			}
			if ch, ok := tok.(xml.CharData); ok {
				s := strings.TrimSpace(string(ch))
				if s != "" {
					b.WriteString(s)
					b.WriteByte(' ')
				}
			}
			if b.Len() > 2<<20 {
				_ = r.Close()
				return "", errors.New("extracted Office text exceeds 2 MiB")
			}
		}
		_ = r.Close()
		b.WriteByte('\n')
	}
	if files == 0 {
		return "", errors.New("office document contains no supported text parts")
	}
	return b.String(), nil
}

// limitedWriter prevents malformed or highly compressed documents from
// expanding into unbounded memory during PDF text extraction.
type limitedWriter struct {
	buffer *bytes.Buffer
	limit  int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	remaining := w.limit - w.buffer.Len()
	if remaining <= 0 {
		return 0, errors.New("extraction output limit exceeded")
	}
	if len(p) > remaining {
		_, _ = w.buffer.Write(p[:remaining])
		return remaining, errors.New("extraction output limit exceeded")
	}
	return w.buffer.Write(p)
}
