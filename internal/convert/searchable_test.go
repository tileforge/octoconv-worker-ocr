package convert

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSearchablePDFMixedPages(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "original.pdf"), filepath.Join(dir, "result.pdf")
	if err := os.WriteFile(src, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	pages := []string{}
	c := SearchablePDF{OCRConverter: OCRConverter{MaxPages: 3, MaxImagePixels: 10000000, run: func(ctx context.Context, name string, args ...string) ([]byte, error) {
		switch name {
		case "pdfinfo":
			if len(args) == 1 {
				return []byte("Pages: 3\n"), nil
			}
			return []byte("Page " + args[1] + " size: 100 x 100 pts\n"), nil
		case "pdftotext":
			if args[1] == "2" {
				return []byte("X"), nil
			}
			return []byte("\f"), nil
		case "pdftoppm":
			pages = append(pages, args[3])
			return nil, os.WriteFile(args[len(args)-1]+".png", pngIHDR(90, 90), 0600)
		case "tesseract":
			if !slices.Contains(args, "textonly_pdf=1") || !slices.Contains(args, "eng+rus") {
				t.Fatal(args)
			}
			return nil, os.WriteFile(args[1]+".pdf", []byte("layer"), 0600)
		case "python3":
			if args[4] != src || args[6] != "1,3" {
				t.Fatal(args)
			}
			return nil, os.WriteFile(args[5], []byte("combined"), 0600)
		}
		t.Fatalf("unexpected tool %s", name)
		return nil, nil
	}}}
	if err := c.Convert(t.Context(), src, dst, nil); err != nil {
		t.Fatal(err)
	}
	a, _ := os.ReadFile(src)
	b, _ := os.ReadFile(dst)
	if string(a) != "original" || string(b) != "combined" || strings.Join(pages, ",") != "1,3" {
		t.Fatal(pages)
	}
}

func TestSearchablePDFTextPassThroughAndLimits(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	src := filepath.Join(dir, "in.pdf")
	if err := os.WriteFile(src, []byte("unchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	c := SearchablePDF{OCRConverter: OCRConverter{MaxPages: 2, run: func(ctx context.Context, name string, args ...string) ([]byte, error) {
		switch name {
		case "pdfinfo":
			return []byte("Pages: 2\n"), nil
		case "pdftotext":
			return []byte("existing text"), nil
		}
		t.Fatalf("unexpected tool %s", name)
		return nil, nil
	}}}
	dst := filepath.Join(dir, "out.pdf")
	if err := c.Convert(t.Context(), src, dst, nil); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dst); !bytes.Equal(b, []byte("unchanged")) {
		t.Fatal("modified input")
	}
	c.MaxPages = 1
	if err := c.Convert(t.Context(), src, filepath.Join(dir, "too-many.pdf"), nil); !errors.Is(err, ErrOCRTooManyPages) {
		t.Fatal(err)
	}
	if err := c.Convert(t.Context(), src, dst, map[string]any{"language": "deu"}); err == nil {
		t.Fatal("unsupported language")
	}
}

func TestSearchableOutputInspectionDeadline(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "in.pdf"), filepath.Join(dir, "out.pdf")
	c := SearchablePDF{OCRConverter: OCRConverter{MaxPages: 2, run: func(ctx context.Context, name string, args ...string) ([]byte, error) {
		switch name {
		case "pdfinfo":
			if len(args) == 1 {
				if args[0] != src {
					return nil, context.DeadlineExceeded
				}
				return []byte("Pages: 1\n"), nil
			}
			return []byte("Page 1 size: 100 x 100 pts\n"), nil
		case "pdftotext":
			return nil, nil
		case "pdftoppm":
			return nil, os.WriteFile(args[len(args)-1]+".png", pngIHDR(90, 90), 0600)
		case "tesseract":
			return nil, os.WriteFile(args[1]+".pdf", []byte("layer"), 0600)
		case "python3":
			return nil, os.WriteFile(args[5], []byte("out"), 0600)
		}
		t.Fatal(name)
		return nil, nil
	}}}
	if err := c.Convert(t.Context(), src, dst, nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("lost deadline: %v", err)
	}
	if _, err := os.Stat(dst); !errors.Is(err, os.ErrNotExist) {
		t.Error("published partial output")
	}
}
