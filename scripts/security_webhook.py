#!/usr/bin/env python3
"""Queue signed GitHub PR events for the local static security reviewer."""

import argparse
import hmac
import json
import os
import subprocess
import sys
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path
from queue import Full, Queue
from threading import Thread

from security_review import REPO_ID

MAX_BODY = 2 * 1024 * 1024
REVIEW_ACTIONS = ("opened", "reopened", "synchronize", "ready_for_review", "edited")


def review_number(payload):
    if payload["repository"]["id"] != REPO_ID or payload["action"] not in REVIEW_ACTIONS:
        return None
    pr = payload["pull_request"]
    head_repo = pr["head"].get("repo") or {}
    if pr["base"]["ref"] != "master" or pr["draft"] is not False or head_repo.get("id") != REPO_ID:
        return None
    if payload["action"] == "edited" and "base" not in payload.get("changes", {}):
        return None
    number = payload["number"]
    if type(number) is not int or not 0 < number < 2**31:
        raise ValueError("Invalid PR number")
    return number


def server(port, secret, jobs):
    class Handler(BaseHTTPRequestHandler):
        timeout = 3

        def reply(self, status):
            self.send_response(status)
            self.send_header("Content-Length", "0")
            self.end_headers()

        def log_message(self, format, *args):
            # Do not send attacker-supplied request text or headers to the journal.
            pass

        def do_GET(self):
            self.reply(204 if self.path == "/health" else 404)

        def do_POST(self):
            if self.path != "/github":
                self.reply(404)
                return
            lengths = self.headers.get_all("Content-Length") or []
            if (len(lengths) != 1 or len(lengths[0]) > 10 or not lengths[0].isascii()
                    or not lengths[0].isdigit() or self.headers.get("Transfer-Encoding")):
                self.reply(400)
                return
            size = int(lengths[0])
            if size > MAX_BODY:
                self.reply(413)
                return
            body = self.rfile.read(size)
            expected = b"sha256=" + hmac.digest(secret, body, "sha256").hex().encode("ascii")
            signature = self.headers.get("X-Hub-Signature-256", "").encode("latin-1")
            if len(body) != size or not hmac.compare_digest(expected, signature):
                self.reply(401)
                return
            if self.headers.get("X-GitHub-Event") != "pull_request":
                self.reply(204)
                return
            try:
                number = review_number(json.loads(body))
            except (AttributeError, KeyError, TypeError, ValueError, RecursionError):
                self.reply(400)
                return
            if number is None:
                self.reply(204)
                return
            try:
                jobs.put_nowait(number)
            except Full:
                self.reply(503)
                return
            print(f"Queued review for PR #{number}.", flush=True)
            self.reply(202)

    return HTTPServer(("127.0.0.1", port), Handler)


def run_reviews(jobs):
    script = Path(__file__).with_name("security_review.py").resolve()
    while True:
        number = jobs.get()
        try:
            print(f"Checking review for PR #{number}.", flush=True)
            subprocess.run(
                [sys.executable, "-B", str(script), "--publish", "--pr", str(number)],
                timeout=600, check=True,
            )
            print(f"Finished checking PR #{number}.", flush=True)
        except (OSError, subprocess.SubprocessError):
            print(f"Review failed for PR #{number}; check journal and rerun manually.", flush=True)
        finally:
            jobs.task_done()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--port", type=int, default=8645)
    parser.add_argument("--secret-file", type=Path, required=True)
    args = parser.parse_args()
    secret = args.secret_file.read_bytes().strip()
    if len(secret) < 32:
        parser.error("Webhook secret must contain at least 32 bytes")
    # Do not pass the service credential directory in the worker environment.
    os.environ.pop("CREDENTIALS_DIRECTORY", None)
    jobs = Queue(maxsize=32)
    with server(args.port, secret, jobs) as http:
        Thread(target=run_reviews, args=(jobs,), daemon=True).start()
        http.serve_forever()


if __name__ == "__main__":
    main()
