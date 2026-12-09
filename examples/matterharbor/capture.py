"""Capture three requests against a scratch MatterHarbor checkout and database."""

import json
import os
from contextlib import contextmanager
from pathlib import Path
import secrets
import subprocess
import sys
import time
from urllib.request import Request, urlopen


HERE = Path(__file__).resolve().parent
REVISION = "688f3afadffffae4baa9c31738a5e1dd2d7c247e"
PROJECT = Path("src/MatterHarbor.Api")
URL = "http://127.0.0.1:15080"
CASE_TITLE = "Demo streetlight repair"


def run(*args, cwd):
    subprocess.run(args, cwd=cwd, check=True)


@contextmanager
def service(command, directory, log_name, env):
    with (directory / log_name).open("w") as log:
        process = subprocess.Popen(command, cwd=directory, env=env, stdout=log, stderr=log)
        try:
            yield process
        finally:
            process.terminate()
            try:
                process.wait(timeout=10)
            except subprocess.TimeoutExpired:
                process.kill()
                process.wait()


def wait_for(check, processes, description):
    deadline = time.monotonic() + 60
    while time.monotonic() < deadline:
        if any(process.poll() is not None for process in processes):
            raise RuntimeError(f"Process exited while waiting for {description}. See local demo logs.")
        if check():
            return
        time.sleep(0.2)
    raise RuntimeError(f"Timed out waiting for {description}. See local demo logs.")


def request_cases(trace_id=None, seed=False):
    headers = {"X-MatterHarbor-User": "alex"}
    body = None
    if seed:
        headers.update({"Content-Type": "application/json", "Idempotency-Key": "demo-case"})
        body = json.dumps({"title": CASE_TITLE, "description": "Fictional test case", "priority": "Normal"}).encode()
    if trace_id:
        headers["traceparent"] = f"00-{trace_id}-{secrets.token_hex(8)}-01"
    with urlopen(Request(URL + "/api/cases/", data=body, headers=headers), timeout=10) as response:
        payload = json.load(response)
    if not seed and [item["title"] for item in payload] != [CASE_TITLE]:
        raise ValueError("Expected the seeded case in the list response")


def complete_capture(path, trace_id):
    if not path.exists():
        return False
    data = path.read_bytes()
    if not data.endswith(b"\n"):
        return False  # The exporter may still be writing a record.
    spans = [
        span
        for line in data.splitlines()
        for resource in json.loads(line)["resourceSpans"]
        for scope in resource["scopeSpans"]
        for span in scope["spans"]
    ]
    if any(span["traceId"] != trace_id for span in spans):
        raise ValueError("Capture contains a trace outside the measured request")
    servers = [span for span in spans if span["kind"] == 2]
    clients = [span for span in spans if span["kind"] == 3]
    if len(spans) < 2:
        return False
    if (
        len(spans) != 2 or len(servers) != 1 or len(clients) != 1
        or clients[0]["parentSpanId"] != servers[0]["spanId"]
        or clients[0]["name"] != "postgresql" or servers[0]["name"] != "GET /api/cases/"
    ):
        raise ValueError("Expected one case-list server span and its database client span")
    return True


def capture(label, work, source):
    directory = work / label
    directory.mkdir()
    binary = source / PROJECT / "bin/Release/net10.0/MatterHarbor.Api.dll"
    env = dict(os.environ, ASPNETCORE_ENVIRONMENT="Development", ASPNETCORE_URLS=URL,
               ConnectionStrings__MatterHarbor="Host=127.0.0.1;Port=15432;Database=postgres;Username=demo",
               OpenTelemetry__OtlpEndpoint="http://127.0.0.1:14317",
               OTEL_TRACES_SAMPLER="parentbased_always_off", OTEL_BSP_SCHEDULE_DELAY="100")
    # Only the measured request has a sampled remote parent. Startup, seed and
    # warm-up use the normal endpoint and never enter the trace export.
    with service(["otelcol", "--config", HERE / "collector.yaml"], directory, "collector.log", env) as collector:
        with service(["dotnet", binary, "--contentRoot", binary.parent], directory, "api.log", env) as api:
            processes = [collector, api]
            # Wait for this API process to own the address before seeding.
            wait_for(lambda: f"Now listening on: {URL}".encode() in (directory / "api.log").read_bytes(),
                     processes, "MatterHarbor to bind its loopback port")
            if label == "baseline":
                request_cases(seed=True)
            for _ in range(3):
                request_cases()
            trace_id = secrets.token_hex(16)
            request_cases(trace_id)
            wait_for(lambda: complete_capture(directory / "capture.jsonl", trace_id),
                     processes, "the measured server and database spans")
    print(f"{label}: captured case-list request and database call", flush=True)


def main(work):
    work.mkdir(parents=True)  # Refuse stale captures and existing checkouts.
    source = work / "source"
    run("git", "init", "-q", source, cwd=work)
    run("git", "fetch", "--depth=1", "https://github.com/ArinF1/MatterHarbor.git", REVISION, cwd=source)
    run("git", "checkout", "--detach", "FETCH_HEAD", cwd=source)
    run("dotnet", "restore", PROJECT, "--locked-mode", cwd=source)
    run("dotnet", "build", PROJECT, "-c", "Release", "--no-restore", cwd=source)
    run("initdb", "-D", "pgdata", "-U", "demo", "-A", "trust", "-E", "UTF8", "--no-locale", cwd=work)
    with (work / "pgdata/postgresql.conf").open("a") as config:
        config.write("\nlisten_addresses = '127.0.0.1'\nport = 15432\nunix_socket_directories = ''\n")
    run("pg_ctl", "-D", "pgdata", "-l", "postgres.log", "-w", "start", cwd=work)
    try:
        capture("baseline", work, source)
        capture("control", work, source)
        run("git", "apply", HERE / "delay.patch", cwd=source)
        run("dotnet", "build", PROJECT, "-c", "Release", "--no-restore", cwd=source)
        capture("slowed", work, source)
    finally:
        run("pg_ctl", "-D", "pgdata", "-m", "fast", "-w", "stop", cwd=work)


if __name__ == "__main__":
    try:
        main(Path(sys.argv[1]).resolve())
    except (OSError, ValueError, TypeError, KeyError, RuntimeError, subprocess.CalledProcessError) as error:
        print(f"Capture failed: {error}", file=sys.stderr)
        sys.exit(2)
