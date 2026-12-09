import json
from pathlib import Path
import tempfile
import unittest

from capture import complete_capture
from gate import gate


class DemoTests(unittest.TestCase):
    def test_partial_and_unrelated_exports_cannot_pass_capture(self):
        with tempfile.TemporaryDirectory() as directory:
            capture = Path(directory) / "capture.jsonl"
            self.assertFalse(complete_capture(capture, "measured"))
            capture.write_bytes(b'{"resourceSpans":')
            self.assertFalse(complete_capture(capture, "measured"))
            span = {"traceId": "warmup"}
            record = {"resourceSpans": [{"scopeSpans": [{"spans": [span]}]}]}
            capture.write_text(json.dumps(record) + "\n")
            with self.assertRaisesRegex(ValueError, "outside the measured request"):
                complete_capture(capture, "measured")

    def test_action_failure_and_wrong_duration_span_cannot_pass_as_demo(self):
        with tempfile.TemporaryDirectory() as directory:
            work = Path(directory)
            for code in ("2", ""):
                with self.assertRaisesRegex(ValueError, "did not complete"):
                    gate(work, code, "1")
            wrong_span = {"kind": "CHANGED", "field": "duration",
                          "span": {"serviceName": "MatterHarbor.Api", "name": "postgresql"}}
            for label, code, findings in (("control", 0, []), ("slowed", 1, [wrong_span])):
                output = work / label / "tracedelta-reports"
                output.mkdir(parents=True)
                (output / "tracedelta-report.json").write_text(json.dumps(
                    {"result": {"exitCode": code}, "findings": findings}))
            with self.assertRaisesRegex(ValueError, "slowed: unexpected findings"):
                gate(work, "0", "1")
