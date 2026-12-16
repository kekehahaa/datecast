"""Check the deployed stack over the same private network as the browser."""
import json
import sys
import time
from urllib.request import urlopen


def get(path):
    with urlopen(f"http://{sys.argv[1]}:{path}", timeout=5) as response:
        if response.status != 200:
            raise SystemExit(f"{path}: HTTP {response.status}")
        return response.read()


def check(condition, message):
    if not condition:
        raise SystemExit(f"FAILED: {message}")
    print(f"OK: {message}")


check(json.loads(get("8080/health"))["status"] == "ok", "API /health")
check(b"SwaggerUIBundle" in get("8080/swagger/index.html"), "Swagger UI")
check("/user/login" in json.loads(get("8080/swagger/doc.json"))["paths"], "OpenAPI")
check(b"datecast_http_requests_total" in get("8080/metrics"), "API metrics")
check(json.loads(get("3000/api/health"))["database"] == "ok", "Grafana")
for _ in range(15):
    result = json.loads(get("9090/api/v1/query?query=up%7Bjob%3D%22datecast%22%7D"))["data"]["result"]
    if result and result[0]["value"][1] == "1":
        break
    time.sleep(2)
else:
    raise SystemExit("Prometheus has no healthy Datecast target")
print("OK: Prometheus up{job=\"datecast\"} = 1")
