import json
import logging
import os

import psycopg
from confluent_kafka import Consumer, KafkaException, Producer

from application import Job, process
from recognizer import pages
from storage import Jobs


def parse_job(payload):
    return Job(document_id=payload["document_id"], path=payload["path"],
               pages_total=payload["pages_total"], force_ocr=payload.get("force_ocr", False))


def encode_event(event):
    topic = "documents.failed" if event.kind == "document_failed" else "recognition.events"
    payload = {"type": event.kind, "document_id": event.document_id}
    if event.page is not None:
        payload.update(page_no=event.page.number, source=event.page.source, text=event.page.text)
    if event.pages_total:
        payload["pages_total"] = event.pages_total
    if event.error:
        payload["error"] = event.error
    return topic, json.dumps(payload, ensure_ascii=False).encode()


def main():
    address = os.getenv("KAFKA_ADDR", "kafka:9092")
    client = Consumer({"bootstrap.servers": address, "group.id": "recognition-jobs",
                       "enable.auto.commit": False, "auto.offset.reset": "earliest",
                       "max.poll.interval.ms": 86400000})
    writer = Producer({"bootstrap.servers": address, "enable.idempotence": True, "message.max.bytes": 10000000})
    directory = os.getenv("PDF_DIR", "/files")

    def send(event):
        topic, payload = encode_event(event)
        errors = []

        def delivered(error, message):
            if error:
                errors.append(error)

        writer.produce(topic, key=event.document_id, value=payload, on_delivery=delivered)
        if writer.flush(30) or errors:
            raise RuntimeError(f"Kafka не подтвердила запись в {topic}: {errors}")

    try:
        with psycopg.connect(os.environ["DATABASE_URL"], autocommit=True) as db:
            client.subscribe(["documents.uploaded"])
            jobs = Jobs(db)
            while True:
                message = client.poll(1)
                if message is None:
                    continue
                if message.error():
                    raise KafkaException(message.error())
                job = parse_job(json.loads(message.value()))
                process(job, jobs, send, lambda current, ready: pages(directory, current, ready))
                client.commit(message=message, asynchronous=False)
    finally:
        client.close()


if __name__ == "__main__":
    logging.basicConfig(level=logging.INFO)
    main()

