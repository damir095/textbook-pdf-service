FROM golang:1.25-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/documents ./cmd/documents && CGO_ENABLED=0 go build -o /bin/cleaning ./cmd/cleaning

FROM python:3.12-slim-bookworm
RUN apt-get update && apt-get install -y --no-install-recommends poppler-utils tesseract-ocr tesseract-ocr-rus tesseract-ocr-eng fonts-dejavu-core && rm -rf /var/lib/apt/lists/*
RUN pip install --no-cache-dir PyMuPDF==1.26.5
WORKDIR /app
COPY --from=build /bin/documents /bin/cleaning /usr/local/bin/
COPY web ./web
COPY scripts/searchable_pdf.py ./searchable_pdf.py
CMD ["documents"]

