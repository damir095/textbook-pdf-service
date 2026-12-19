generate:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.10
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.27.3
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.27.3
	python -m pip install grpcio-tools==1.75.1
	python scripts/generate.py

test:
	go test -cover ./...
	python -m unittest discover -s recognition -p "test_*.py"

up:
	docker compose up --build -d

