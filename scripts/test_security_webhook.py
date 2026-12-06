import hmac
import json
import unittest
from http.client import HTTPConnection
from queue import Queue
from threading import Thread

from security_webhook import server


class WebhookTests(unittest.TestCase):
    def setUp(self):
        self.secret = b"test-credential-only"
        self.jobs = Queue(maxsize=1)
        self.http = server(0, self.secret, self.jobs)
        self.thread = Thread(target=self.http.serve_forever)
        self.thread.start()
        self.addCleanup(self.http.server_close)
        self.addCleanup(self.thread.join)
        self.addCleanup(self.http.shutdown)

    def post(self, *, event="pull_request", valid=True, branch="master", draft=False,
             action="opened", repo_id=1469270794, head_repo_id: int | None = 1469270794, number=15):
        head_repo = None if head_repo_id is None else {"id": head_repo_id}
        body = json.dumps({"action": action, "number": number, "repository": {"id": repo_id},
                           "pull_request": {"base": {"ref": branch}, "draft": draft,
                                            "head": {"repo": head_repo}}}).encode()
        signature = hmac.digest(self.secret if valid else b"wrong", body, "sha256").hex()
        connection = HTTPConnection("127.0.0.1", self.http.server_port, timeout=2)
        try:
            connection.request("POST", "/github", body, {"X-GitHub-Event": event,
                               "X-Hub-Signature-256": "sha256=" + signature})
            return connection.getresponse().status
        finally:
            connection.close()

    def test_eligible_event_queues_only_pr_number(self):
        self.assertEqual(self.post(action="synchronize"), 202)
        self.assertEqual(self.jobs.get_nowait(), 15)

    def test_unsigned_event_never_queues(self):
        self.assertEqual(self.post(valid=False), 401)
        self.assertTrue(self.jobs.empty())

    def test_ping_and_out_of_scope_events_never_queue(self):
        self.assertEqual(self.post(event="ping"), 204)
        self.assertEqual(self.post(repo_id=1), 204)
        self.assertEqual(self.post(branch="other"), 204)
        self.assertEqual(self.post(draft=True), 204)
        self.assertEqual(self.post(action="closed"), 204)
        self.assertEqual(self.post(action="edited"), 204)
        self.assertTrue(self.jobs.empty())

    def test_invalid_number_is_rejected(self):
        self.assertEqual(self.post(number=True), 400)
        self.assertTrue(self.jobs.empty())

    def test_fork_and_deleted_head_repository_never_queue(self):
        for repo_id in (1, None):
            with self.subTest(repo_id=repo_id):
                self.assertEqual(self.post(head_repo_id=repo_id), 204)
                self.assertTrue(self.jobs.empty())

    def test_full_queue_reports_failure(self):
        self.jobs.put_nowait(13)
        self.assertEqual(self.post(), 503)
        self.assertEqual(self.jobs.get_nowait(), 13)
