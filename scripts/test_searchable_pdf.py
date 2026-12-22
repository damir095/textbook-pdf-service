"""Regression test for the searchable PDF builder (no Kafka required)."""
import os
import tempfile
import unittest
from pathlib import Path

import pymupdf as pdf
from searchable_pdf import ExportError, convert, keep_word_boxes


def fontfile():
    if "WINDIR" in os.environ:
        return str(Path(os.environ["WINDIR"]) / "Fonts" / "arial.ttf")
    return "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"


class SearchableTest(unittest.TestCase):
    def test_alignment_failure(self):
        with self.assertRaises(ExportError):
            keep_word_boxes([([0], [1, 2, 3, 4], "cat")], "dog", "dog")

    def test_corrected_word_equal_position_and_cache(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            source, out, cache = [root/name for name in ("source.pdf", "result.pdf", "layout.json")]
            with pdf.open() as doc:
                page = doc.new_page(width=400, height=200)
                page.insert_text((32,72),"Первое cлово",fontsize=24,fontname="demo",fontfile=fontfile())
                page.insert_text((32,122),"Вторая строка",fontsize=20,fontname="demo",fontfile=fontfile())
                gold = page.search_for("cлово")[0]
                doc.save(source)
            rows = [{"source":"layer","raw":"Первое cлово\nВторая строка","clean":"Первое слово\nВторая строка"}]
            convert(source,out,rows,cache,fontfile())
            self.assertTrue(cache.is_file())
            with pdf.open(out) as rendered:
                page = rendered[0]
                self.assertFalse(page.search_for("cлово"))
                hit, = page.search_for("слово")
                self.assertGreater((hit & gold).width, gold.width*.9)
                self.assertGreater((hit & gold).height, gold.height*.6)
                text = [" ".join(x.split()) for x in page.get_text(sort=True).splitlines() if x.strip()]
                self.assertEqual(text, ["Первое слово", "Вторая строка"])
            cached_time = cache.stat().st_mtime_ns
            convert(source, root/"second.pdf", rows, cache, fontfile())
            self.assertEqual(cache.stat().st_mtime_ns, cached_time)

if __name__ == "__main__":
    unittest.main()
