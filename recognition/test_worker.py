import json
import unittest
from unittest.mock import Mock, patch

import pymupdf

from application import DocumentError, Event, Job, Page, process
from recognizer import read_page, pages
from worker import encode_event, parse_job


class RecognitionTest(unittest.TestCase):
    def setUp(self):
        self.job = Job("sample", "sample.pdf", 2)
        self.jobs, self.send, self.source = Mock(), Mock(), Mock()
        self.jobs.start.return_value = ("recognizing", 1)

    def test_resume_from_last_confirmed_page(self):
        page = Page(2, "ocr", "Text")
        self.source.return_value = [page]
        process(self.job, self.jobs, self.send, self.source)
        self.source.assert_called_once_with(self.job, 1)
        self.assertEqual(self.send.call_args_list[0].args, (Event("page_recognized", "sample", page=page),))
        self.assertEqual(self.send.call_args_list[1].args, (Event("document_recognized", "sample", pages_total=2),))
        self.jobs.save.assert_called_with("sample", "done", 2)

    def test_already_finished(self):
        self.jobs.start.return_value = ("done", 2)
        process(self.job, self.jobs, self.send, self.source)
        self.source.assert_not_called()
        self.send.assert_not_called()

    def test_broker_error_keeps_job_retryable(self):
        self.source.return_value = [Page(2, "ocr", "Text")]
        self.send.side_effect = RuntimeError("unavailable")
        with self.assertRaises(RuntimeError):
            process(self.job, self.jobs, self.send, self.source)
        self.jobs.save.assert_not_called()

    def test_bad_document_publishes_failure(self):
        self.source.side_effect = DocumentError("unreadable")
        process(self.job, self.jobs, self.send, self.source)
        self.send.assert_called_once_with(Event("document_failed", "sample", error="unreadable"))
        self.jobs.save.assert_called_once_with("sample", "failed", 1)

    def test_kafka_schema(self):
        self.assertEqual(parse_job({"document_id": "sample", "path": "sample.pdf", "pages_total": 2}), self.job)
        self.assertTrue(parse_job({"document_id": "sample", "path": "sample.pdf",
                                        "pages_total": 2, "force_ocr": True}).force_ocr)
        topic, payload = encode_event(Event("page_recognized", "sample", page=Page(2, "ocr", "строка")))
        self.assertEqual(topic, "recognition.events")
        self.assertEqual(json.loads(payload), {"type": "page_recognized", "document_id": "sample",
                                                "page_no": 2, "source": "ocr", "text": "строка"})

    def test_layer_and_scan_strategies(self):
        with pymupdf.open() as book:
            page = book.new_page()
            page.insert_text((40, 60), "My page")
            self.assertEqual(read_page(page), ("layer", "My page"))
            with patch("recognizer.subprocess.run") as run:
                run.return_value.stdout = b"From scan"
                self.assertEqual(read_page(page, force_ocr=True), ("ocr", "From scan"))
                self.assertEqual(read_page(book.new_page()), ("ocr", "From scan"))
                self.assertTrue(run.call_args.kwargs["input"].startswith(b"\x89PNG"))

    def test_bad_path(self):
        with self.assertRaises(DocumentError):
            list(pages(".", Job("sample", "../file", 2), 0))
