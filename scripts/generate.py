import os
import subprocess
from pathlib import Path
from grpc_tools import protoc

root = Path(__file__).resolve().parents[1]
os.chdir(root)
options = ["protoc", "-I.", "--go_out=paths=source_relative:.", "--go-grpc_out=paths=source_relative:.",
           "--grpc-gateway_out=paths=source_relative,grpc_api_configuration=config/http.yaml:.",
           "--openapiv2_out=grpc_api_configuration=config/http.yaml:.", "api/textbook.proto"]
if protoc.main(options):
    raise SystemExit(1)
subprocess.run(["go", "run", "./scripts/strip"], check=True)

