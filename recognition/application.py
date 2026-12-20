from dataclasses import dataclass


class DocumentError(Exception):
    pass


@dataclass(frozen=True)
class Job:
    document_id: str
    path: str
    pages_total: int
    force_ocr: bool = False


@dataclass(frozen=True)
class Page:
    number: int
    source: str
    text: str


@dataclass(frozen=True)
class Event:
    kind: str
    document_id: str
    page: Page | None = None
    pages_total: int = 0
    error: str = ""


def process(job, jobs, send, source):
    key = job.document_id
    state, ready = jobs.start(key)
    if state in ("done", "failed"):
        return
    try:
        for page in source(job, ready):
            send(Event("page_recognized", key, page=page))
            ready = page.number
            jobs.save(key, "recognizing", ready)
    except DocumentError as error:
        send(Event("document_failed", key, error=str(error)))
        jobs.save(key, "failed", ready)
        return
    send(Event("document_recognized", key, pages_total=job.pages_total))
    jobs.save(key, "done", ready)

