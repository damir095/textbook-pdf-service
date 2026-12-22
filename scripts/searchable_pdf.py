"""Build a searchable PDF from the page text already stored by the service."""
import csv
import io
import json
import os
import subprocess
import sys
import tempfile
from collections import defaultdict
from pathlib import Path

import pymupdf as pdf

OCR_DPI = 240
PDF_DPI = 150
MAX_PDF_BYTES = 64 << 20
MAX_OCR_PIXELS = 12_000_000
MAX_PAGES = 20


class ExportError(Exception):
    pass


def raster(page, dpi, colorspace):
    scale = dpi / 72
    if (page.rect * scale).irect.width * (page.rect * scale).irect.height > MAX_OCR_PIXELS:
        raise ExportError("too_large")
    return page.get_pixmap(dpi=dpi, colorspace=colorspace, alpha=False)


def extract_layout(page, source):
    if source == "layer":
        return [[list(w[5:7]), list(w[:4]), w[4]] for w in page.get_text("words", sort=True)]
    if source != "ocr":
        raise ExportError("alignment")
    pix = raster(page, OCR_DPI, pdf.csGRAY)
    result = subprocess.run(
        [os.getenv("TESSERACT_CMD", "tesseract"), "stdin", "stdout",
         "-l", os.getenv("OCR_LANG", "rus+eng"), "tsv"],
        input=pix.tobytes("png"), capture_output=True, check=True, timeout=30,
    )
    s = 72 / OCR_DPI
    words = []
    for row in csv.DictReader(io.StringIO(result.stdout.decode("utf-8")), delimiter="\t"):
        text = (row["text"] or "").strip()
        if row["level"] != "5" or not text:
            continue
        x, y, w, h = (int(row[k]) for k in ("left", "top", "width", "height"))
        key = [int(row[k]) for k in ("block_num", "par_num", "line_num")]
        words.append([key, [x*s, y*s, (x+w)*s, (y+h)*s], text])
    return words


def keep_word_boxes(layout, raw, clean):
    # Existing cleanup substitutes letters in place. If token boundaries changed,
    # do not guess where a cleaned word belongs.
    raw_tokens = raw.replace("\u00ad", "").split()
    clean_tokens = clean.split()
    if [text.replace("\u00ad", "") for _, _, text in layout] != raw_tokens:
        raise ExportError("alignment")
    if len(raw_tokens) != len(clean_tokens):
        raise ExportError("alignment")
    return [(line, box, word) for (line, box, _), word in zip(layout, clean_tokens)]


def write_text(page, words, font, fontfile):
    page.insert_font(fontname="positioned", fontfile=fontfile)
    groups = defaultdict(list)
    for line, box, text in words:
        groups[tuple(line)].append((box, text))
    for group in groups.values():
        top = min(box[1] for box, _ in group)
        bottom = max(box[3] for box, _ in group)
        size = (bottom - top) / (font.ascender - font.descender)
        for (x0, _, x1, _), text in group:
            baseline = pdf.Point(x0, top + font.ascender * size)
            width = font.text_length(text, fontsize=size)
            if width and x1 > x0:
                page.insert_text(baseline, text, fontsize=size, fontname="positioned", render_mode=3,
                                 morph=(baseline, pdf.Matrix((x1-x0)/width, 1)))


def convert(source, destination, pages, cache=None, fontfile=None):
    fontfile = fontfile or os.getenv("PDF_EXPORT_FONT", "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
    font = pdf.Font(fontfile=fontfile)
    existing = None
    if cache and cache.is_file():
        try:
            existing = json.loads(cache.read_text(encoding="utf-8"))
        except (OSError, ValueError):
            pass
    fresh = []
    total_pixels = 0
    with pdf.open(source) as book, pdf.open() as output:
        if len(book) != len(pages) or not 1 <= len(pages) <= MAX_PAGES:
            raise ExportError("too_large")
        for idx, (page, data) in enumerate(zip(book, pages)):
            if page.rotation:
                raise ExportError("rotation")
            layout = existing[idx] if isinstance(existing, list) and len(existing)==len(pages) else extract_layout(page, data["source"])
            words = keep_word_boxes(layout, data["raw"], data["clean"])
            fresh.append(layout)
            pix = raster(page, PDF_DPI, pdf.csRGB)
            total_pixels += pix.width * pix.height
            if total_pixels > 36_000_000:
                raise ExportError("too_large")
            result = output.new_page(width=page.rect.width, height=page.rect.height)
            result.insert_image(result.rect, pixmap=pix)
            write_text(result, words, font, fontfile)
        output.subset_fonts()
        output.save(destination, deflate=True, garbage=4)
    if Path(destination).stat().st_size > MAX_PDF_BYTES:
        raise ExportError("too_large")
    if cache and not cache.is_file():
        # A concurrent reader sees either the whole coordinate file or no file.
        tmp = None
        try:
            with tempfile.NamedTemporaryFile(mode="w", encoding="utf-8", dir=cache.parent, delete=False) as handle:
                tmp = Path(handle.name)
                json.dump(fresh, handle, ensure_ascii=False)
            os.replace(tmp, cache)
        except OSError:
            pass  # The layout cache is optional; the output is already built.
        finally:
            if tmp and tmp.exists():
                tmp.unlink(missing_ok=True)


if __name__ == "__main__":
    try:
        src, dest = map(Path, sys.argv[1:3])
        convert(src, dest, json.load(sys.stdin), src.with_suffix(".layout-v1.json"))
    except ExportError as error:
        sys.stderr.write(str(error))
        sys.exit(2)
