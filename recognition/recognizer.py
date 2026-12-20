import os
import subprocess
from pathlib import Path

import pymupdf

from application import DocumentError, Page


def read_page(page, force_ocr=False):
    if not force_ocr:
        layer = page.get_text(sort=True).strip()
        if any(char.isalnum() for char in layer):
            return "layer", layer
    pixmap = page.get_pixmap(dpi=240, colorspace=pymupdf.csGRAY)
    try:
        result = subprocess.run(
            [os.getenv("TESSERACT_CMD", "tesseract"), "stdin", "stdout", "-l", os.getenv("OCR_LANG", "rus+eng")],
            input=pixmap.tobytes("png"), capture_output=True, check=True, timeout=120,
        )
    except (subprocess.CalledProcessError, subprocess.TimeoutExpired) as error:
        raise DocumentError(f"Tesseract: страница {page.number + 1}") from error
    return "ocr", result.stdout.decode("utf-8").strip()


def pages(directory, job, ready):
    filename = job.document_id + ".pdf"
    if job.path != filename or Path(filename).name != filename:
        raise DocumentError("Неверное имя PDF")
    try:
        with pymupdf.open(Path(directory) / filename) as book:
            if book.needs_pass or len(book) != job.pages_total:
                raise DocumentError("PDF защищён или изменилось число страниц")
            for index in range(ready, len(book)):
                source, text = read_page(book[index], job.force_ocr)
                yield Page(index + 1, source, text.replace("\x00", ""))
    except (pymupdf.FileDataError, pymupdf.EmptyFileError, FileNotFoundError) as error:
        raise DocumentError("PDF повреждён или недоступен") from error

