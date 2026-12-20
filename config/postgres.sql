CREATE DATABASE document_db;
CREATE DATABASE recognition_db;
CREATE DATABASE cleaning_db;
\connect document_db
CREATE TABLE documents (
 id text PRIMARY KEY, sha256 text NOT NULL UNIQUE, path text NOT NULL,
 status text NOT NULL DEFAULT 'uploaded', pages_ready integer NOT NULL DEFAULT 0,
 pages_total integer NOT NULL CHECK (pages_total > 0), error text NOT NULL DEFAULT '',
 force_ocr boolean NOT NULL DEFAULT false,
 dispatched boolean NOT NULL DEFAULT false, created_at timestamptz NOT NULL DEFAULT now()
);
\connect recognition_db
CREATE TABLE jobs (
 document_id text PRIMARY KEY, status text NOT NULL, pages_ready integer NOT NULL DEFAULT 0
);
\connect cleaning_db
CREATE TABLE pages (
 document_id text NOT NULL, page_no integer NOT NULL CHECK (page_no>0), source text NOT NULL,
 raw_text text NOT NULL, clean_text text, PRIMARY KEY(document_id,page_no)
);
