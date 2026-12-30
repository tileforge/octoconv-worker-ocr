package convert

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const OperationSearchable = "searchable"

// SearchablePDF preserves PDF page artwork and adds a separate invisible
// text layer. For standalone images Tesseract writes the image and text.
type SearchablePDF struct{ OCRConverter }

func (SearchablePDF) Operation() string { return OperationSearchable }
func (SearchablePDF) Pairs() []Pair {
	var pairs []Pair
	for _, f := range ocrSourceFormats {
		pairs = append(pairs, Pair{From: f, To: "pdf"})
	}
	return pairs
}

func (c SearchablePDF) Convert(ctx context.Context, input, output string, opts map[string]any) error {
	language, err := ocrLanguage(opts)
	if err != nil {
		return err
	}
	switch language {
	case "":
		language = "eng+rus"
	case "eng", "rus", "eng+rus", "rus+eng":
	default:
		return errors.New("ocr: invalid searchable language")
	}
	if NormalizeFormat(filepath.Ext(output)) != "pdf" || input == output {
		return errors.New("ocr: expected separate PDF output")
	}
	dir := filepath.Dir(output)
	tmp, err := ocrPageWorkDir(output)
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	dest := filepath.Join(tmp, "result.pdf")
	source := NormalizeFormat(filepath.Ext(input))
	switch source {
	case "pdf":
		if err := c.overlay(ctx, dir, tmp, input, dest, language); err != nil {
			return err
		}
	case "png", "jpg", "tiff", "webp":
		if err := enforceImagePixelBound(input, c.MaxImagePixels); err != nil {
			return err
		}
		args := ocrTesseractArgs(input, strings.TrimSuffix(dest, ".pdf"), ocrLanguageArgs(language), "pdf")
		if _, err := c.exec(ctx, dir, "tesseract", args...); err != nil {
			return fmt.Errorf("ocr: image PDF: %w", err)
		}
	default:
		return errors.New("ocr: unsupported source")
	}
	info, err := statOutput(dest)
	if err != nil || info.Size() == 0 {
		return errors.New("ocr: no PDF produced")
	}
	if info.Size() > int64(c.outputLimit()) {
		return ErrOutputTooLarge
	}
	if source != "pdf" {
		guard, err := c.ocrPDFGuardStage(ctx, dir, dest)
		if err != nil {
			return err
		}
		if guard.totalPages < 1 {
			return errors.New("ocr: empty PDF")
		}
	}
	return os.Rename(dest, output)
}

func (c SearchablePDF) overlay(ctx context.Context, dir, tmp, input, dest, language string) error {
	guard, err := c.ocrPDFGuardStage(ctx, dir, input)
	if err != nil {
		return err
	}
	if guard.totalPages < 1 {
		return errors.New("ocr: empty PDF")
	}
	var pages, fragments []string
	remaining := int64(c.outputLimit())
	for i := 1; i <= guard.totalPages; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		text, err := c.exec(ctx, dir, "pdftotext", ocrTextLayerPageArgs(input, i)...)
		if err != nil {
			return fmt.Errorf("ocr: inspect text: %w", err)
		}
		// Even a single existing identifier must not be duplicated.
		if countNonWhitespace(text) > 0 {
			continue
		}
		path, err := c.layer(ctx, dir, tmp, input, language, i)
		if err != nil {
			return fmt.Errorf("ocr: page %d: %w", i, err)
		}
		info, err := statOutput(path)
		if err != nil {
			return err
		}
		remaining -= info.Size()
		if remaining < 0 {
			return ErrOutputTooLarge
		}
		pages = append(pages, strconv.Itoa(i))
		fragments = append(fragments, path)
	}
	if len(pages) == 0 {
		raw, err := readCapped(input, c.outputLimit())
		if err != nil {
			return err
		}
		return writeNewFile(dest, raw, 0600)
	}
	// Build one stream of overlays and explicitly map it to the original
	// page numbers. The input PDF remains the primary document.
	layers := filepath.Join(tmp, "layers.pdf")
	args := append([]string{"--empty", "--pages"}, fragments...)
	args = append(args, "--", layers)
	if _, err := c.exec(ctx, dir, "qpdf", args...); err != nil {
		return fmt.Errorf("ocr: join text layers: %w", err)
	}
	if _, err := c.exec(ctx, dir, "qpdf", input, "--overlay", layers, "--to="+strings.Join(pages, ","), "--", dest); err != nil {
		return fmt.Errorf("ocr: overlay text: %w", err)
	}
	count, err := c.ocrPDFGuardStage(ctx, dir, dest)
	if err != nil || count.totalPages != guard.totalPages {
		return errors.New("ocr: changed page count")
	}
	return nil
}

func (c SearchablePDF) layer(ctx context.Context, dir, tmp, input, language string, page int) (string, error) {
	info, err := c.exec(ctx, dir, "pdfinfo", ocrPDFPageSizeArgs(input, page)...)
	if err != nil {
		return "", err
	}
	w, h, ok := parsePdfinfoPerPagePageSize(info, page)
	if !ok {
		return "", errors.New("missing page dimensions")
	}
	if err := enforcePageBoxBound(w, h, ocrRasterizeDPI, c.MaxImagePixels); err != nil {
		return "", err
	}
	base := filepath.Join(tmp, "scan")
	if _, err := c.exec(ctx, dir, "pdftoppm", ocrRasterizePageArgs(input, base, page, ocrRasterizeDPI)...); err != nil {
		return "", err
	}
	png := base + ".png"
	defer os.Remove(png)
	if err := enforceImagePixelBound(png, c.MaxImagePixels); err != nil {
		return "", err
	}
	result := filepath.Join(tmp, "layer-"+strconv.Itoa(page))
	args := ocrTesseractArgs(png, result, ocrLanguageArgs(language), "")
	args = append(args, "--dpi", strconv.Itoa(ocrRasterizeDPI), "-c", "textonly_pdf=1", "pdf")
	if _, err := c.exec(ctx, dir, "tesseract", args...); err != nil {
		return "", err
	}
	return result + ".pdf", nil
}
