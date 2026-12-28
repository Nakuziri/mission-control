import os
import json
import tempfile
import unittest
from unittest.mock import patch

from missionctl.claude_hook import human_block_reason


class HumanBlockReasonTests(unittest.TestCase):
    def test_explicit_human_wait_is_blocked(self):
        reason = human_block_reason({"last_assistant_message": "I need your approval before deploying."})
        self.assertEqual(reason, "I need your approval before deploying.")

    def test_explicit_override_is_blocked(self):
        with patch.dict(os.environ, {"MISSION_CONTROL_HUMAN_BLOCKED": "1"}):
            self.assertEqual(human_block_reason({}), "Blocked; human input is required")

    def test_normal_stop_is_not_blocked(self):
        self.assertIsNone(human_block_reason({"last_assistant_message": "Finished the implementation and tests."}))

    def test_transcript_fallback_is_blocked(self):
        with tempfile.NamedTemporaryFile(mode="w", suffix=".jsonl") as transcript:
            transcript.write(json.dumps({"type": "assistant", "message": {"content": [{"type": "text", "text": "I am waiting for your approval."}]}}) + "\n")
            transcript.flush()
            self.assertEqual(
                human_block_reason({"transcript_path": transcript.name}),
                "I am waiting for your approval.",
            )
