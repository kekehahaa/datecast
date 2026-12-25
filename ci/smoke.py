
"""Check the deployed stack over the same private network as the browser."""
import json
import sys
import time
from urllib.error import HTTPError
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
paths = json.loads(get("8080/swagger/doc.json"))["paths"]
check("/user/login" in paths, "OpenAPI")
for route in ("forecast", "recommendation", "best-time", "outfit"):
    path = f"/auth/weather/{route}"
    check({"BearerAuth": []} in paths[path]["get"]["security"], f"OpenAPI {path}")
    try:
        get(f"8080{path}")
    except HTTPError as error:
        check(error.code == 401, f"{path} requires authentication")
    else:
        raise SystemExit(f"FAILED: {path} accepted an anonymous request")
metrics = get("8080/metrics")
for name in ("datecast_http_requests_total", "datecast_openmeteo_requests_total",
             "datecast_weather_cache_hits_total"):
    check(name.encode() in metrics, name)
check(json.loads(get("3000/api/health"))["database"] == "ok", "Grafana")
for _ in range(15):
    result = json.loads(get("9090/api/v1/query?query=up%7Bjob%3D%22datecast%22%7D"))["data"]["result"]
    if result and result[0]["value"][1] == "1":
        break
    time.sleep(2)
else:
    raise SystemExit("Prometheus has no healthy Datecast target")
print("OK: Prometheus up{job=\"datecast\"} = 1")
