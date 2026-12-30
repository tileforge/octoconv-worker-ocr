"""Placement regression tests for the Python helper installed in the OCR image."""
import unittest
from types import SimpleNamespace
from overlay import placement


class Placement(unittest.TestCase):
    def test_clip_to_media_and_ignore_trim(self):
        page=SimpleNamespace(cropbox=(-100,0,600,800),mediabox=(0,0,600,800),
                             trimbox=(100,20,550,700),obj={})
        layer=SimpleNamespace(mediabox=(0,0,600,800))
        self.assertEqual([float(x) for x in placement(page,layer).split()],[1,0,0,1,0,0])
        page.cropbox=(700,0,900,100)
        with self.assertRaises(ValueError):
            placement(page,layer)

    def test_rotated_page(self):
        page=SimpleNamespace(cropbox=(20,40,620,840),mediabox=(0,0,680,900),obj={"/Rotate":90})
        layer=SimpleNamespace(mediabox=(0,0,800,600))
        self.assertEqual([float(x) for x in placement(page,layer).split()],[0,1,-1,0,620,40])


if __name__=="__main__":
    unittest.main()
