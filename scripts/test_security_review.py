import json
import os
import subprocess
import unittest
from unittest.mock import patch

import security_review as reviewer


FILE = {
    "filename": "cmd/demo/main.go", "additions": 2, "deletions": 1,
    "patch": "@@ -16,2 +16,3 @@\n-old\n+new\n context\n+more\n\\ No newline at end of file",
}
BASE, HEAD = "a" * 40, "b" * 40
PR = {"state": "open", "draft": False, "changed_files": 1,
      "base": {"ref": "master", "sha": BASE},
      "head": {"sha": HEAD, "repo": {"id": 1469270794}}}
FINDING = {"kind": "unbounded_retention", "file": 1, "line": 16, "side": "RIGHT"}


class InlineReviewTests(unittest.TestCase):
    @patch.object(reviewer, "gh")
    def test_fork_and_deleted_head_repository_skip_review(self, gh):
        for repo in ({"id": 1}, None):
            with self.subTest(repo=repo):
                gh.reset_mock()
                gh.side_effect = [json.dumps(dict(PR, head=dict(PR["head"], repo=repo)))]
                reviewer.process(15, True)
                gh.assert_called_once_with("api", "repos/runm717123/cfgm/pulls/15")

    @unittest.skipUnless(os.environ.get("CFGM_TEST_HERMES"), "requires Hermes subscription")
    def test_live_hermes_reviews_text_without_tools(self):
        sources, anchors = reviewer.review_input([FILE], 1)
        try:
            result = reviewer.review(sources, "This test patch has no security findings.")
        except subprocess.CalledProcessError as error:
            self.fail(f"Hermes exited with status {error.returncode}")
        self.assertEqual(reviewer.review_comments(result, anchors), ([], False))

    def test_only_changed_lines_are_valid_anchors(self):
        anchors = reviewer.review_input([FILE], 1)[1]
        self.assertEqual(anchors, {1: (FILE["filename"], {("LEFT", 16), ("RIGHT", 16), ("RIGHT", 18)})})

    def test_incomplete_patch_is_not_reviewed(self):
        with self.assertRaises(ValueError):
            reviewer.review_input([dict(FILE, additions=3)], 1)
        with self.assertRaises(ValueError):
            reviewer.review_input([FILE], 2)

    def test_known_finding_uses_fixed_text_and_exact_anchor(self):
        anchors = reviewer.review_input([FILE], 1)[1]
        comments, manual = reviewer.review_comments({"findings": [FINDING], "manual_review": False}, anchors)
        self.assertFalse(manual)
        self.assertEqual(len(comments), 1)
        self.assertEqual(comments[0]["path"], FILE["filename"])
        self.assertEqual((comments[0]["side"], comments[0]["line"]), ("RIGHT", 16))
        self.assertIn("grows without a bound", comments[0]["body"])

    def test_invalid_or_unstructured_output_is_not_published(self):
        anchors = reviewer.review_input([FILE], 1)[1]
        for invalid in (dict(FINDING, line=17), dict(FINDING, line=True),
                        dict(FINDING, kind="unknown"), dict(FINDING, body="arbitrary model output")):
            with self.subTest(invalid=invalid), self.assertRaises(ValueError):
                reviewer.review_comments({"findings": [invalid], "manual_review": False}, anchors)

    def test_manual_review_is_not_reported_as_clean(self):
        self.assertEqual(reviewer.review_comments({"findings": [], "manual_review": True}, {}), ([], True))

    @patch.object(reviewer, "policy", return_value="Trusted policy")
    @patch.object(reviewer, "review", return_value={"findings": [FINDING], "manual_review": False})
    @patch.object(reviewer, "gh")
    def test_publish_and_dedupe_formal_review(self, gh, _review, _policy):
        marker = f"<!-- cfgm-hermes-inline:{BASE}:{HEAD} -->"
        posted = {"id": 17, "body": marker + "\nSummary", "state": "COMMENTED", "commit_id": HEAD,
                  "user": {"login": "runm717123"}}
        listed_comment = {"id": 19}
        posted_comment = {"id": 19, "pull_request_review_id": 17, "path": FILE["filename"],
                          "side": "RIGHT", "original_line": 16,
                          "body": reviewer.FINDING_TEXT["unbounded_retention"]}
        gh.side_effect = list(map(json.dumps, [PR, [[]], [[FILE]], PR, PR, posted, posted,
                                              [[listed_comment]], posted_comment, PR, [[posted]]]))
        reviewer.process(15, True)
        reviewer.process(15, True)
        writes = [call for call in gh.call_args_list if "POST" in call.args]
        self.assertEqual(len(writes), 1)
        self.assertTrue(writes[0].args[1].endswith("/pulls/15/reviews"))
        payload = json.loads(writes[0].kwargs["body"])
        self.assertEqual((payload["event"], payload["commit_id"]), ("COMMENT", HEAD))
        self.assertEqual(payload["comments"][0]["line"], 16)

    @patch.object(reviewer, "policy", return_value="Trusted policy")
    @patch.object(reviewer, "review", return_value={"findings": [FINDING], "manual_review": False})
    @patch.object(reviewer, "gh")
    def test_changed_head_prevents_publication(self, gh, _review, _policy):
        gh.side_effect = list(map(json.dumps, [PR, [[]], [[FILE]], PR, dict(PR, head=dict(PR["head"], sha="c" * 40))]))
        reviewer.process(15, True)
        self.assertFalse(any("POST" in call.args for call in gh.call_args_list))
