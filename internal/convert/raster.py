"""Normalize TIFF and WebP frames in the private job directory."""
from pathlib import Path
import sys

from PIL import Image, ImageSequence, ImageOps


def export(source, listing, pages, remaining, pixels):
    with Image.open(source, formats=("TIFF", "WEBP")) as image, listing.open("x") as output:
        for number, frame in enumerate(ImageSequence.Iterator(image), start=1):
            if pages and number > pages:
                raise ValueError("too many frames")
            if pixels and frame.width * frame.height > pixels:
                raise ValueError("image too large")
            dest = listing.parent / f"frame-{number}.png"
            src = ImageOps.exif_transpose(frame)
            if "A" in src.getbands() or "transparency" in src.info:
                rgba = src.convert("RGBA")
                rgb = Image.new("RGB", src.size, "white")
                rgb.paste(rgba, mask=rgba.getchannel("A"))
            else:
                rgb = src.convert("RGB")
            rgb.save(dest, format="PNG", dpi=src.info.get("dpi", (300,300)))
            remaining -= dest.stat().st_size
            if remaining < 0:
                raise ValueError("image scratch limit")
            print(dest, file=output)


if __name__ == "__main__":
    export(sys.argv[1], Path(sys.argv[2]), *map(int, sys.argv[3:]))
