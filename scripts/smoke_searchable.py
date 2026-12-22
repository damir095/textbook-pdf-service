"""Local end-to-end check of the API, Go cleanup and PDF builder."""
import base64
import json
import sys
import time
from pathlib import Path
from urllib.error import HTTPError, URLError
from urllib.request import build_opener, ProxyHandler, Request

import pymupdf as pdf

BASE = "http://127.0.0.1:8080"
HTTP = build_opener(ProxyHandler({}))


def req(route, payload=None):
    if payload is None:
        return HTTP.open(BASE+route,timeout=140)
    return HTTP.open(Request(BASE+route,json.dumps(payload).encode(),
        {"Content-Type":"application/json"}),timeout=15)


def processed(data, force=False):
    with req("/api/documents", {"pdf":base64.b64encode(data).decode(),"forceOcr":force}) as result:
        ident = json.load(result)["id"]
    path = "/api/documents/" + ident
    deadline=time.monotonic()+80
    while time.monotonic()<deadline:
        with req(path+"/status") as result:
            st = json.load(result)
        if st["status"]=="done":
            return path
        if st["status"]=="failed":
            raise RuntimeError(st)
        time.sleep(.5)
    raise RuntimeError("processing timeout")


def export(path):
    try:
        with req(path+"/searchable") as response:
            assert response.headers.get_content_type()=="application/pdf"
            return response.read()
    except HTTPError as e:
        raise RuntimeError(e.code, e.read().decode()) from e


def run(font, original_scan):
    limit = time.monotonic()+45
    while True:
        try:
            with req("/") as response:
                assert 'id="export-pdf"' in response.read().decode()
            break
        except (URLError, AssertionError):
            if time.monotonic()>limit:
                raise
            time.sleep(1)
    with pdf.open() as fixture:
        for visible in ("Тестовое cлово", "Проверочное слово"):
            p=fixture.new_page(width=440,height=240)
            p.insert_text((32,72),visible,fontsize=24,fontname="demo",fontfile=font)
        original=fixture.tobytes()
    path = processed(original)
    with req(path+"/text?first=1&last=2") as response:
        pages=json.load(response)["pages"]
    assert pages[0]["rawText"]=="Тестовое cлово" and pages[0]["cleanText"]=="Тестовое слово",pages
    with pdf.open(stream=export(path)) as final:
        assert len(final)==2 and final[0].search_for("слово") and not final[0].search_for("cлово")
        assert final[1].search_for("Проверочное слово")
    with req(path+"/file") as response:
        assert base64.b64decode(json.load(response)["pdf"])==original
    path = processed(Path(original_scan).read_bytes(),True)
    with pdf.open(stream=export(path)) as final:
        assert len(final)==1 and final[0].search_for("распазнавание")
        assert not final[0].search_for("СТАРЫЙСЛОЙ")
    with pdf.open(stream=export(path)) as repeat:
        assert repeat[0].search_for("распазнавание")
    print("END_TO_END_OK", path)


if __name__ == "__main__":
    run(*sys.argv[1:3])
