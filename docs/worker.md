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

If sandbox initialization or the startup check fails, the worker exits
with status 1. Status 78 belongs to the per-job helper when sandbox setup
fails before it launches the engine.

`tesseract`, `pdfinfo`, `pdftoppm`, and `pdftotext` must be on `PATH`.
The optional `ocr-searchable` profile also needs `python3`, pikepdf and
Pillow with TIFF and WebP support. Run `python3 -IB -c 'import pikepdf, PIL'`
before starting this profile.
`OCR_THREADS`, when set to a positive integer, sets `OMP_THREAD_LIMIT` for
tesseract. `TESSDATA_PREFIX` is passed through when it is set. The default engine
budget is 744s (`OCR_ENGINE_TIMEOUT`). `OCR_MAX_PAGES` defaults to 200.
`OCR_MAX_IMAGE_PIXELS` defaults to 100000000. Landlock confines the four programs
to the job directory. `OCR_SANDBOX_DISABLED=true` turns that off.

## Preview support

The [render manifest](../schema/manifest-ocr-render.json) lists five sources.
The renderer can produce PNG previews from JPG, PNG, TIFF, WebP and PDF.
For multi-page TIFFs it uses the first image. The renderer uses Poppler for PDFs and skips
text recognition.
The Standalone `ocr` profile provisions conversion only. Check Core support
before registering a renderer. The protocol renderer uses a 1280-pixel square.
Direct converter tests can set `size` from 256 to 2048.

## Manual configuration

Use direct file access (`WORKER_FILE_ACCESS=direct` on Core). Provide
signed HTTPS links that work without redirects. File downloads and uploads
carry no session or attempt token, so a gateway that requires those tokens
cannot serve this worker.

The worker needs a writable job directory under `TMPDIR` or, by default,
`/tmp`.

Only sandboxed startup requires the worker account to create a test
directory in `/var/tmp`. This check runs before the connection to Core.

With the sandbox enabled, Landlock ABI 1 and 2 cannot restrict file
truncation. In every mode, use filesystem permissions to protect files
outside the job directory from modification by the worker account.

The [Dockerfile](../Dockerfile) installs both language packs and copies them
to the directory allowed by Landlock. For a manual Debian 12 installation,
run the following once as an administrator to prepare that same directory.

```bash
apt-get update
apt-get install -y --no-install-recommends ca-certificates poppler-utils \
  fonts-dejavu-core tesseract-ocr tesseract-ocr-eng tesseract-ocr-rus python3-pikepdf python3-pil
mkdir -p /usr/local/lib /usr/local/share/tessdata
cp -a /usr/share/tesseract-ocr/5/tessdata/. /usr/local/share/tessdata/
```

Switch back to the unprivileged worker account. Verify that Tesseract lists
both `eng` and `rus` from the directory granted to the sandbox.

```bash
export TESSDATA_PREFIX=/usr/local/share/tessdata
tesseract --list-langs
```

If either language is missing, check the installed packages and the copied
files before starting the worker.

Run the commands below from the `octoconv-worker-ocr` root with Go 1.27.3
or later.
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

### Standalone preview role

On Core versions that provide the `ocr-render` profile, enable that
profile for `render` to PNG. It can run independently of `ocr` conversion.
The [Standalone manifest](../schema/manifest-ocr-render-standalone.json) assigns
only PDF to OCR. Image handles JPG, PNG, TIFF and WebP.
Use a separate worker identity. Omit conversion options on preview jobs.

## Automatic previews

With a compatible Core, include a multipart field named `preview` when
submitting a conversion. For example, `{"enabled":true,"sizes":[128,512,1280],"format":"webp"}`
requests three square stills from the original input. The feature is off
by default. The conversion worker uses its local renderer and the same
job directory. No separate render profile is required for these files.
Read `outputs` by role. Missing previews do not replace the primary result.

Automatic previews look for content on at most the first eight pages.
Explicit render requests keep their existing page selection.
