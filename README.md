# 🐙 OctoConv OCR Worker

Extract text from scanned pages using Tesseract and Poppler. Choose plain text for
reading or keep the word positions for layout analysis.

<p align="center">
  <picture>
    <source media="(max-width: 600px)" srcset="assets/readme/hero-mobile.svg">
    <img src="assets/readme/hero.svg" width="100%"
         alt="A scanned invoice becomes searchable text.">
  </picture>
</p>

[Quick start](#quick-start) · [Formats](#formats-and-options) · [Worker setup](docs/worker.md) · [Manifest](schema/manifest-ocr-convert.json)

## Searchable PDF

Enable the optional `ocr-searchable` profile. Manual installations also need
Python 3 with pikepdf and Pillow. See the [Debian packages](docs/worker.md). Send one PDF, PNG, JPEG,
TIFF or WebP with `operation=searchable` and `target=pdf`. The default
language is `eng+rus`. Select `eng`, `rus` or `rus+eng` via `opts.language`.

```sh
curl -H "Authorization: ApiKey $OCTOCONV_API_KEY" \
  -F operation=searchable -F target=pdf -F file=@scan.pdf \
  -F 'opts={"language":"rus+eng"}' "$OCTOCONV_URL/v1/jobs"
```

Poppler checks each PDF page for existing text. A page with any extractable
non-whitespace text is skipped, including a scan with a digital header.
Tesseract recognizes the other pages at 300 dpi. pikepdf overlays only invisible
text on those pages. A PDF with text on every page passes through unchanged.
Images use Tesseract's PDF writer. OCR accuracy depends on the original.
A blank page can remain without text. Keep the original for signed documents.

## Formats and options

| Target | What you get |
|---|---|
| `txt` | Plain text |
| `hocr` | HTML with recognized words and their locations |
| `alto` | ALTO XML for page layout and text |

Inputs can be JPG, PNG, TIFF, WebP or PDF. All five support all three
targets. The default recognition language is English (`eng`). Use `rus`
for Russian or `eng+rus` for mixed text. Install the matching language data.

## Quick start

In an [OctoConv Standalone](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md) checkout, add `ocr` to
`COMPOSE_PROFILES` in `deploy/standalone/.env`. Keep any existing profiles.
Run `docker compose up -d --build` from `deploy/standalone`. The stack configures
the worker certificate and manifest. Use a Linux host or VM with Landlock.

Save a legible scan as `invoice.png`. The request selects English.

From the input directory, submit the job with Bash and curl. Use a client
key from [Standalone](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md#client-access).

```bash
API=http://127.0.0.1:8090
read -rs -p 'OctoConv API key ' OCTOCONV_API_KEY
printf 'Authorization: ApiKey %s\n' "$OCTOCONV_API_KEY" |
  curl -q --noproxy 127.0.0.1 -fsS "$API/v1/jobs" -H @- \
  -F operation=convert -F target=txt \
  -F 'opts={"language":"eng"}' \
  -F file=@invoice.png
```

Use the returned `job_id` to [check the job](https://github.com/tileforge/octoconv/blob/main/docs/API.md) with the same key.

**Expected result** — A plain text transcript. Once the job is `done`, follow the signed
download link using your installation's trusted CA.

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
