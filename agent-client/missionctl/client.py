from __future__ import annotations

import json
import os
import time
import uuid
from dataclasses import dataclass
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen


@dataclass
class MissionControlClient:
    base_url: str | None = None
    agent_id: str | None = None
    agent_type: str | None = None
    timeout: float = 5.0

    def __post_init__(self) -> None:
        self.base_url = (self.base_url or os.getenv("MISSION_CONTROL_URL", "http://127.0.0.1:8080")).rstrip("/")
        self.agent_id = self.agent_id or os.getenv("MISSION_CONTROL_AGENT_ID", "agent")
        self.agent_type = self.agent_type or os.getenv("MISSION_CONTROL_AGENT_TYPE", self.agent_id)

    def register(self, *, run_id: str, name: str, description: str = "", **fields) -> dict:
        mission_id = fields.pop("mission_id", run_id)
        fields.setdefault("linear_url", os.getenv("MISSION_CONTROL_LINEAR_URL", ""))
        fields.setdefault("epic_id", os.getenv("MISSION_CONTROL_EPIC_ID", ""))
        fields.setdefault("milestone_id", os.getenv("MISSION_CONTROL_MILESTONE_ID", ""))
        return self._post("/register", {
            "mission_id": mission_id,
            "run_id": run_id,
            "agent_id": self.agent_id,
            "agent_type": self.agent_type,
            "name": name,
            "description": description,
            "status": fields.pop("status", "registered"),
            "progress": fields.pop("progress", 0),
            **fields,
        })

    def update(self, *, run_id: str, status: str | None = None, progress: float | None = None, event_type: str = "run.updated", **fields) -> dict:
        payload = self._event(run_id, event_type, status=status, progress=progress, **fields)
        return self._post("/pulse", payload)

    def update_details(self, *, run_id: str, **fields) -> dict:
        """Patch any mission context field without replacing other fields."""
        return self.update(run_id=run_id, event_type="mission.context.updated", **fields)

    set_context = update_details

    def block(self, *, run_id: str, reason: str, **fields) -> dict:
        return self.update(run_id=run_id, status="blocked", blocker_msg=reason, **fields)

    def complete(self, *, run_id: str, progress: float = 100, **fields) -> dict:
        return self.update(run_id=run_id, status="complete", progress=progress, **fields)

    def fail(self, *, run_id: str, reason: str, **fields) -> dict:
        return self.update(run_id=run_id, status="failed", blocker_msg=reason, **fields)

    def _event(self, run_id: str, event_type: str, **fields) -> dict:
        payload = {key: value for key, value in fields.items() if value is not None}
        return {
            "event_id": str(uuid.uuid4()),
            "event_type": event_type,
            "sequence": time.time_ns(),
            "mission_id": run_id,
            "run_id": run_id,
            "agent_id": self.agent_id,
            "agent_type": self.agent_type,
            **payload,
        }

    def _post(self, path: str, payload: dict) -> dict:
        request = Request(
            f"{self.base_url}{path}",
            data=json.dumps(payload).encode("utf-8"),
            headers={"Content-Type": "application/json", "Accept": "application/json"},
            method="POST",
        )
        try:
            with urlopen(request, timeout=self.timeout) as response:
                return json.loads(response.read().decode("utf-8"))
        except HTTPError as exc:
            body = exc.read().decode("utf-8", errors="replace")
            raise RuntimeError(f"Mission Control returned HTTP {exc.code}: {body}") from exc
        except URLError as exc:
            raise RuntimeError(f"Mission Control is unreachable at {self.base_url}: {exc.reason}") from exc
