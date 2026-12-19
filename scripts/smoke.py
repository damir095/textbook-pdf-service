import argparse
import base64
import io
import json
import time
from urllib.request import Request, urlopen

import pymupdf
from PIL import Image, ImageDraw, ImageFont


def example():
    scan = Image.new("RGB", (850, 360), "white")
    draw = ImageDraw.Draw(scan)
    draw.text((40, 100), "LESSON TWO", font=ImageFont.load_default(size=66), fill="black")
    png = io.BytesIO()
    scan.save(png, "PNG")
    with pymupdf.open() as pdf:
        pdf.new_page(width=425, height=180).insert_text((24,80), "LESSON ONE", fontsize=28)
        page = pdf.new_page(width=425, height=180)
        page.insert_image(page.rect, stream=png.getvalue())
        return pdf.tobytes()


def call(base, route, payload=None):
    data = json.dumps(payload).encode() if payload is not None else None
    request = Request(base + route, data=data, headers={"Content-Type": "application/json"})
    with urlopen(request, timeout=15) as response:
        return json.load(response)


def run(base):
    pdf = example()
    upload = {"pdf": base64.b64encode(pdf).decode()}
    key = call(base, "/api/documents", upload)["id"]
    assert call(base, "/api/documents", upload)["id"] == key
    path = "/api/documents/" + key
    deadline = time.monotonic() + 120
    while True:
        state = call(base, path + "/status")
        if state["status"] == "done":
            break
        if state["status"] == "failed" or time.monotonic() > deadline:
            raise RuntimeError(state)
        time.sleep(0.5)
    assert state["pagesReady"] == state["pagesTotal"] == 2, state
    pages = call(base, path + "/text?first=1&last=2")["pages"]
    assert [page["source"] for page in pages] == ["layer", "ocr"], pages
    for page, expected in zip(pages, ("LESSON ONE", "LESSON TWO")):
        assert page["cleaned"] and expected in page["cleanText"].upper(), page
    assert base64.b64decode(call(base,path+"/file")["pdf"]) == pdf
    assert call(base, path + "/text?first=1&last=2")["pages"] == pages
    print(json.dumps({"document":key,"status":state,"pages":pages}, ensure_ascii=False))
    return key


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--url", default="http://127.0.0.1:8080")
    run(parser.parse_args().url)

