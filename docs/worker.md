# Run the OCR worker

[Overview](../README.md) · [Standalone](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md) · [Remote enrollment](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/REMOTE.md)

## Installation

In an [OctoConv Standalone](https://github.com/tileforge/octoconv/blob/main/deploy/standalone/README.md) checkout, add `ocr` to
`COMPOSE_PROFILES` in `deploy/standalone/.env`. Keep any existing profiles.
Run `docker compose up -d --build` from `deploy/standalone`. The stack configures
the worker certificate and manifest. Use a Linux host or VM with Landlock.

For a remote instance, select `ocr` in `REMOTE_WORKERS` and use
`octoconv worker token create --type ocr` on the issuer. Follow the linked
enrollment guide for fingerprint verification, key renewal and revocation.

## Build from source

To build this worker separately, switch to the root of the
`octoconv-worker-ocr` checkout. Use its [Dockerfile](../Dockerfile).

```bash
docker build -t octoconv-ocr-worker .
```

The [manifest](../schema/manifest-ocr-convert.json) declares `octoconv.convert.ocr`
version 1. Core must approve it before the worker can receive jobs.

## Runtime requirements

`tesseract`, `pdfinfo`, `pdftoppm`, and `pdftotext` must be on `PATH`.
`OCR_THREADS`, when set to a positive integer, sets `OMP_THREAD_LIMIT` for
tesseract. `TESSDATA_PREFIX` is passed through when it is set. The default engine
budget is 744s (`OCR_ENGINE_TIMEOUT`). `OCR_MAX_PAGES` defaults to 200.
`OCR_MAX_IMAGE_PIXELS` defaults to 100000000. Landlock confines the four programs
to the job directory. `OCR_SANDBOX_DISABLED=true` turns that off. A sandbox setup
failure exits 78.

## Preview support

The [render manifest](../schema/manifest-ocr-render.json) lists five sources.
The renderer can produce PNG previews from JPG, PNG and PDF. TIFF and WebP
previews currently fail with `cannot draw`. Both formats remain available
for OCR text extraction. The renderer uses Poppler for PDFs and skips
text recognition.
The Standalone `ocr` profile provisions conversion only. Check Core support
before registering a renderer. The protocol renderer uses a 1280-pixel square.
Direct converter tests can set `size` from 256 to 2048.

## Manual configuration

The worker account needs write access to `/var/tmp` for the startup
sandbox check. The worker creates a test directory there before connecting
to Core. On Landlock ABI 1 and 2, the kernel cannot restrict file
truncation. Use filesystem permissions to protect files outside the job
directory from modification by the worker account.

The [Dockerfile](../Dockerfile) installs both language packs and copies them
to the directory allowed by Landlock. For a manual Debian 12 installation,
run the following once as an administrator to prepare that same directory.

```bash
apt-get update
apt-get install -y --no-install-recommends ca-certificates poppler-utils \
  fonts-dejavu-core tesseract-ocr tesseract-ocr-eng tesseract-ocr-rus
mkdir -p /usr/local/lib /usr/local/share/tessdata
cp -a /usr/share/tesseract-ocr/5/tessdata/. /usr/local/share/tessdata/
```

Switch back to the unprivileged worker account. Run the commands below
from the `octoconv-worker-ocr` root with Go 1.27.3 or later.
Use one approved worker UUID and one matching manifest per process.
Mount credentials read-only. The certificate's worker UUID must match
the approved identity, and the manifest must match the approved bytes.

```bash
go build -o ./bin/ocr-worker ./cmd/ocr-worker
export TESSDATA_PREFIX=/usr/local/share/tessdata
export OCR_PROTOCOL_CORE_URL='https://workers.example.org:8443'
export OCR_PROTOCOL_CLIENT_CERT=/identity/public.crt
export OCR_PROTOCOL_CLIENT_KEY=/identity/private.key
export OCR_PROTOCOL_CLIENT_CA=/identity/ca.crt
export OCR_PROTOCOL_WORKER_ID="$(cat /identity/worker.id)"
export OCR_PROTOCOL_MANIFEST_PATH=schema/manifest-ocr-convert.json
./bin/ocr-worker
```

Replace the example Core hostname with your installation's DNS name.
Leave `OCR_WORKER_CONCURRENCY` unset or set it to `1`.
The worker refuses to start with `DATABASE_URL` or `REDIS_ADDR` set.
It pulls one job at a time over [Worker Protocol v2](https://github.com/tileforge/octoconv/blob/main/docs/WORKER-PROTOCOL.md).
The route prefix remains `/worker/v1/`.
