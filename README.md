# 🐙 OctoConv OCR Worker

Extract plain text or word positions from scans with Tesseract and Poppler.
To keep the original page layout, create a PDF with a searchable text layer.

<p align="center">
  <picture>
    <source media="(max-width: 600px)" srcset="assets/readme/hero-mobile.svg">
    <img src="assets/readme/hero.svg" width="100%"
         alt="A scanned invoice becomes searchable text.">
  </picture>
</p>

[Quick start](#quick-start) · [Formats](#formats-and-options) · [Searchable PDF](#searchable-pdf) ·
[Worker setup](docs/worker.md) · [Manifest](schema/manifest-ocr-convert.json)

## Quick start

**Run the worker** on a Linux host or VM with Landlock.
From the root of a fresh [OctoConv Standalone](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md) checkout, run

```sh
./octoconv install --profiles ocr
```

**Existing installation.** Changing profiles can restart Core. During a
maintenance window, stop new submissions, [pause active roles](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md#pause-for-maintenance)
and wait for running jobs to finish. Add `ocr` to `COMPOSE_PROFILES`
in `deploy/standalone/.env`, keeping the profiles already enabled.
From `deploy/standalone`, run `(unset COMPOSE_PROFILES && docker compose up -d --build)`
so the shell does not override the saved list. Check worker sessions
and resume only the roles you paused.

**Extract English text.** Run this example from the Core checkout root.
Use Bash, curl 7.76+ and a [client key](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md#client-access).

```bash
# Use a trusted host. Before entering a key, check that Core owns the
# loopback port with docker compose ps core in deploy/standalone.
# Set API_PORT to the published port if it differs from 8090.
API="http://127.0.0.1:${API_PORT:-8090}"
read -rs -p 'OctoConv API key ' OCTOCONV_API_KEY
printf 'Authorization: ApiKey %s\n' "$OCTOCONV_API_KEY" |
  curl -q --noproxy 127.0.0.1 -sS --fail-with-body "$API/v1/jobs" -H @- \
  -F operation=convert -F target=txt \
  -F 'opts={"language":"eng"}' -F file=@internal/e2e/testdata/text_sample.png
```

Enter the `job_id` from the response to [check the job](https://github.com/tileforge/octoconv/blob/main/docs/API.md).

```bash
read -r -p 'Job ID ' JOB_ID
printf 'Authorization: ApiKey %s\n' "$OCTOCONV_API_KEY" |
  curl -q --noproxy 127.0.0.1 -sS --fail-with-body "$API/v1/jobs/$JOB_ID" -H @-
```

Repeat the status request while the job is `queued` or `active`. If it
fails, check `error_code`. When it is `done`, open `download_url` with the
[installation CA](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md#client-access).
Keep the signed link private and send the API key only to Core.

**Expected result** — A text file containing “Hello OctoConv OCR”.

## Formats and options

| Target | What you get |
|---|---|
| `txt` | Plain text |
| `hocr` | HTML with recognized words and their locations |
| `alto` | ALTO XML for page layout and text |

For `operation=convert`, inputs can be JPG, PNG, TIFF, WebP or PDF.
All five support all three targets. The default recognition language is English (`eng`). Use `rus`
for Russian or `eng+rus` for mixed text. Install the matching language data.

The default limits are 200 PDF pages and 100 million pixels per image.
For a PNG preview without text recognition, enable `ocr-render` and send a
PDF with `operation=render` and `target=png`. The [Standalone render
manifest](schema/manifest-ocr-render-standalone.json) accepts only PDFs.

## Searchable PDF

Enable the optional `ocr-searchable` [profile](schema/manifest-ocr-searchable.json). Manual installations also need
Python 3 with pikepdf and Pillow. See the [Debian packages](docs/worker.md).
Send one PDF, PNG, JPEG, TIFF or WebP with `operation=searchable` and
`target=pdf`. The default language is `eng+rus`. Select `eng`, `rus` or `rus+eng` via `opts.language`.

Use a local `scan.pdf` and the API address and key from [Quick start](#quick-start).

```bash
printf 'Authorization: ApiKey %s\n' "$OCTOCONV_API_KEY" |
  curl -q --noproxy 127.0.0.1 -sS --fail-with-body "$API/v1/jobs" -H @- \
  -F operation=searchable -F target=pdf -F file=@scan.pdf \
  -F 'opts={"language":"rus+eng"}'
```

Poppler checks each PDF page for existing text. A page with any extractable
non-whitespace text is skipped, including a scan with a digital header.
Tesseract recognizes the other pages at 300 dpi. pikepdf overlays only invisible
text on those pages. A PDF with text on every page passes through unchanged.
Images use Tesseract's PDF writer. OCR accuracy depends on the original.
A blank page can remain without text. Keep the original for signed documents.

## Run a worker

[Setup and runtime limits](docs/worker.md) cover local builds, manual mTLS
configuration and the engine dependencies. For a worker on another machine,
follow [remote enrollment](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/REMOTE.md) with role `ocr`.

## Optional resource metrics

Set `OCTOCONV_WORKER_METRICS=1` inside a dedicated container with a private
cgroup v2 namespace to report CPU usage, memory and process uptime to Core.
100% CPU represents one logical CPU. Set `OCTOCONV_WORKER_VERSION` to an
optional build identifier. Unsupported counters are omitted. By default
the worker sends the original protocol v2 heartbeat.

## Development

From the repository root with [mise](https://mise.jdx.dev/), run

```sh
mise install
mise run build
mise run lint
mise run test
```

The worker binary goes into `bin/`. The tasks use Go's existing build,
vet and test commands.

Without mise, use Go 1.27.3 or later.

```bash
go build ./...
go vet ./...
go test ./...
```

## License

This repository does not specify a project license.
