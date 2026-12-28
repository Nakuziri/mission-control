from __future__ import annotations

import hashlib
import json
import os
import sys
from pathlib import Path

from .client import MissionControlClient


HUMAN_BLOCK_MARKERS = (
    "needs a person",
    "needs human",
    "human intervention",
    "manual intervention",
    "waiting on you",
    "waiting for your",
    "requires your approval",
    "requires approval",
    "awaiting approval",
    "need your approval",
    "cannot continue until you",
    "blocked by human",
)


def human_block_reason(payload: dict) -> str | None:
    """Return a human-block reason when Stop clearly reports one.

    Agents can force deterministic behavior with MISSION_CONTROL_HUMAN_BLOCKED=1;
    otherwise this only promotes explicit human-waiting language, avoiding a
    false blocked state for ordinary completed or paused sessions.
    """
    explicit = os.getenv("MISSION_CONTROL_HUMAN_BLOCKED", "").lower() in {"1", "true", "yes"}
    if payload.get("human_blocked") is True or payload.get("mission_control_status") == "blocked":
        explicit = True
    message = str(payload.get("last_assistant_message") or payload.get("reason") or "").strip()
    if not message:
        message = _last_assistant_message(payload.get("transcript_path"))
    if explicit:
        return message or "Blocked; human input is required"
    lowered = message.lower()
    if any(marker in lowered for marker in HUMAN_BLOCK_MARKERS):
        return message
    return None


def _last_assistant_message(transcript_path: str | None) -> str:
    """Read the latest assistant text from Claude's JSONL transcript when needed."""
    if not transcript_path:
        return ""
    try:
        lines = Path(transcript_path).read_text().splitlines()
    except (OSError, UnicodeError):
        return ""
    for line in reversed(lines):
        try:
            record = json.loads(line)
        except json.JSONDecodeError:
            continue
        if record.get("type") != "assistant":
            continue
        message = record.get("message", {})
        content = message.get("content", "") if isinstance(message, dict) else ""
        if isinstance(content, str):
            return content.strip()
        if isinstance(content, list):
            text = " ".join(
                item.get("text", "")
                for item in content
                if isinstance(item, dict) and item.get("type") == "text"
            )
            if text.strip():
                return text.strip()
    return ""


def _configured_milestones(state: dict) -> list[dict]:
    raw = os.getenv("MISSION_CONTROL_MILESTONES_JSON")
    if raw:
        try:
            value = json.loads(raw)
            if isinstance(value, list):
                return value
        except json.JSONDecodeError:
            print("missionctl hook: invalid MISSION_CONTROL_MILESTONES_JSON", file=sys.stderr)
    return state.get("milestones", [])


def _record_task(milestones: list[dict], payload: dict, status: str) -> list[dict]:
    if not milestones:
        milestones = [{
            "id": os.getenv("MISSION_CONTROL_MILESTONE_ID", "execution"),
            "name": os.getenv("MISSION_CONTROL_MILESTONE_NAME", "Execution"),
            "status": "active",
            "progress": 0,
            "tasks": [],
        }]
    milestone_id = payload.get("milestone_id") or os.getenv("MISSION_CONTROL_MILESTONE_ID")
    milestone = next((item for item in milestones if item.get("id") == milestone_id), None) if milestone_id else None
    milestone = milestone or next((item for item in milestones if item.get("status") == "active"), milestones[0])
    tasks = milestone.setdefault("tasks", [])
    task_id = str(payload.get("task_id") or payload.get("task_subject") or "task")
    task = next((item for item in tasks if str(item.get("id")) == task_id), None)
    if task is None:
        task = {"id": task_id, "title": payload.get("task_subject") or task_id, "status": status, "progress": 100 if status == "complete" else 0}
        tasks.append(task)
    else:
        task["status"] = status
        task["progress"] = 100 if status == "complete" else task.get("progress", 0)
    completed = sum(1 for item in tasks if item.get("status") == "complete")
    milestone["progress"] = round((completed / len(tasks)) * 100) if tasks else 0
    milestone["status"] = "complete" if tasks and completed == len(tasks) else "active"
    return milestones


def handle(event: str, payload: dict) -> None:
    project_dir = os.getenv("CLAUDE_PROJECT_DIR", os.getcwd())
    session_id = str(payload.get("session_id") or os.getenv("CLAUDE_SESSION_ID") or "default")
    state_key = hashlib.sha256(f"{project_dir}:{session_id}".encode()).hexdigest()[:24]
    state_dir = Path(os.getenv("MISSION_CONTROL_STATE_DIR", "~/.missionctl")).expanduser()
    state_dir.mkdir(parents=True, exist_ok=True)
    state_file = state_dir / f"claude-{state_key}.json"
    state = json.loads(state_file.read_text()) if state_file.exists() else {}
    run_id = state.get("run_id", f"claude-{session_id}")
    project_name = Path(project_dir).name or "agent session"
    client = MissionControlClient(agent_id=f"claude:{session_id}", agent_type="claude")
    # Child-agent hooks carry agent_id, but session_id still identifies the
    # orchestrating conversation. Child activity updates that parent run.
    child_agent_id = payload.get("agent_id")
    child_agent_type = payload.get("agent_type") or "subagent"
    parent_run_id = f"claude-{session_id}"

    try:
        if event == "SessionStart":
            if child_agent_id:
                return
            milestones = _configured_milestones(state)
            client.register(run_id=run_id, name=f"Claude / {project_name}", description=f"Orchestrating Claude session in {project_dir}", status="active", metadata={"project_dir": project_dir, "run_scope": "orchestrator"}, milestones=milestones)
            state_file.write_text(json.dumps({"run_id": run_id, "project_dir": project_dir, "milestones": milestones}))
        elif event == "PreCompact":
            client.update(run_id=run_id, status="active", current_task="Compacting session context")
        elif event == "PostToolUse":
            tool = payload.get("tool_name") or payload.get("tool", {}).get("name") or "tool call"
            prefix = f"Subagent {child_agent_type}: " if child_agent_id else ""
            client.update(run_id=parent_run_id if child_agent_id else run_id, status="active", current_task=f"{prefix}Using {tool}")
        elif event == "SubagentStart":
            client.update(run_id=parent_run_id, status="active", current_task=f"Delegated to {child_agent_type}")
        elif event == "SubagentStop":
            client.update(run_id=parent_run_id, status="active", current_task=f"Subagent {child_agent_type} completed")
        elif event == "TaskCreated":
            milestones = _record_task(_configured_milestones(state), payload, "active")
            client.update(run_id=parent_run_id if child_agent_id else run_id, status="active", current_task=f"Task created: {payload.get('task_subject') or 'task'}", milestones=milestones)
            state_file.write_text(json.dumps({**state, "run_id": run_id, "project_dir": project_dir, "milestones": milestones}))
        elif event == "TaskCompleted":
            milestones = _record_task(_configured_milestones(state), payload, "complete")
            client.update(run_id=parent_run_id if child_agent_id else run_id, status="active", current_task=f"Task completed: {payload.get('task_subject') or 'task'}", milestones=milestones)
            state_file.write_text(json.dumps({**state, "run_id": run_id, "project_dir": project_dir, "milestones": milestones}))
        elif event == "Stop":
            blocked_reason = human_block_reason(payload)
            if blocked_reason:
                client.block(run_id=run_id, reason=blocked_reason, current_task="Blocked; awaiting human input")
            else:
                client.update(run_id=run_id, status="active", current_task="Session stopped; awaiting final status")
    except Exception as exc:
        # Telemetry must never block or fail the agent session.
        print(f"missionctl hook: {exc}", file=sys.stderr)
