"""Placement regression tests for the Python helper installed in the OCR image."""
import unittest
from pathlib import Path
import subprocess
import tempfile
import pikepdf as pdf
from types import SimpleNamespace
from overlay import main, placement


class Placement(unittest.TestCase):
    def test_clip_to_media_and_ignore_trim(self):
        page=SimpleNamespace(cropbox=(-100,0,600,800),mediabox=(0,0,600,800),
                             trimbox=(100,20,550,700),obj={})
        layer=SimpleNamespace(mediabox=(0,0,600,800))
        self.assertEqual([float(x) for x in placement(page,layer).split()],[1,0,0,1,0,0])
        page.cropbox=(700,0,900,100)
        with self.assertRaises(ValueError):
            placement(page,layer)

    def test_real_overlay_preserves_artwork_and_text(self):
        def page(doc, text, hidden=False, size=(600,800)):
            p = doc.add_blank_page(page_size=size)
            p.resources.Font = pdf.Dictionary(F1=pdf.Dictionary(
                Type=pdf.Name.Font, Subtype=pdf.Name.Type1, BaseFont=pdf.Name.Helvetica))
            command = "3 Tr" if hidden else ""
            marks = "" if hidden else "0 0 1 rg 32 45 38 720 re f "
            stream = marks + f"BT /F1 12 Tf {command} 100 700 Td ({text}) Tj ET"
            p.Contents = doc.make_stream(stream.encode("ascii"))
            return p

        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            src, dst = root / "mixed.pdf", root / "result.pdf"
            with pdf.Pdf.new() as original:
                scan = page(original, "")
                scan.CropBox = [20, 40, 600, 800]
                scan.TrimBox = [140, 90, 520, 600]
                page(original, "digital").TrimBox = [120, 120, 500, 660]
                original.save(src)
            with pdf.Pdf.new() as layer:
                page(layer, "scanned", True, (580,760))
                layer.save(root / "layer-1.pdf")
            main(src, dst, "1")
            def render(path):
                return subprocess.check_output(["pdftoppm","-r","72","-cropbox",path])
            self.assertEqual(render(src), render(dst))
            text = subprocess.check_output(["pdftotext",dst,"-"]).decode().split("\f")
            self.assertEqual([s.strip() for s in text[:2]], ["scanned","digital"])
            boxes = subprocess.check_output(["pdftotext","-bbox","-cropbox",dst,"-"])
            self.assertIn(b'xMin="100.000000"',boxes)

    def test_rotated_page(self):
        page=SimpleNamespace(cropbox=(20,40,620,840),mediabox=(0,0,680,900),obj={"/Rotate":90})
        layer=SimpleNamespace(mediabox=(0,0,800,600))
        self.assertEqual([float(x) for x in placement(page,layer).split()],[0,1,-1,0,620,40])


if __name__=="__main__":
    unittest.main()
