"""Append invisible text in CropBox coordinates without clipping original art."""
import math
import sys
from pathlib import Path

import pikepdf as pdf


def placement(page, layer):
    # Poppler rasterizes the intersection, even for inverted boxes.
    def bounds(box):
        x0, y0, x1, y1 = map(float, box)
        return min(x0,x1), min(y0,y1), max(x0,x1), max(y0,y1)

    crop = bounds(page.cropbox)
    media = bounds(page.mediabox)
    left, bottom = max(crop[0],media[0]), max(crop[1],media[1])
    right, top = min(crop[2],media[2]), min(crop[3],media[3])
    w, h = right-left, top-bottom
    x0, y0, width, height = map(float, layer.mediabox)
    if x0 or y0 or min(w, h, width, height) <= 0:
        raise ValueError("invalid PDF bounds")
    # pdftoppm already rotated the raster. Map its coordinates back to
    # unrotated user space before the reader applies the page rotation.
    angle = int(page.obj.get("/Rotate", 0)) % 360
    matrix = {
        0: (w/width, 0, 0, h/height, left, bottom),
        90: (0, h/width, -w/height, 0, right, bottom),
        180: (-w/width, 0, 0, -h/height, right, top),
        270: (0, -h/width, w/height, 0, left, top),
    }[angle]
    if not all(math.isfinite(v) for v in matrix):
        raise ValueError("invalid transform")
    return " ".join(f"{v:.10f}" for v in matrix)


def main(source, result, pages):
    with pdf.open(source) as document:
        for number in map(int, pages.split(",")):
            page = document.pages[number - 1]
            layer = Path(result).parent / f"layer-{number}.pdf"
            with pdf.open(layer) as overlay:
                if len(overlay.pages) != 1:
                    raise ValueError("expected one OCR page")
                text = overlay.pages[0]
                matrix = placement(page, text)
                resource = document.copy_foreign(text.as_form_xobject())
                name = page.add_resource(resource, pdf.Name.XObject, prefix="OCText")
                page.contents_add(b"q\n", prepend=True)
                page.contents_add(f"\nQ\nq {matrix} cm {name} Do Q\n".encode("ascii"))
        document.save(result)


if __name__ == "__main__":
    main(*sys.argv[1:])
