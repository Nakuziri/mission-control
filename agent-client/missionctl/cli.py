from __future__ import annotations

import argparse
import json
import sys

from .client import MissionControlClient
from .claude_hook import handle as handle_claude_hook


def main() -> None:
    parser = argparse.ArgumentParser(prog="missionctl")
    parser.add_argument("action", choices=["register", "update", "context", "block", "complete", "fail", "hook"])
    parser.add_argument("--run-id")
    parser.add_argument("--name")
    parser.add_argument("--description")
    parser.add_argument("--status")
    parser.add_argument("--progress", type=float)
    parser.add_argument("--current-task")
    parser.add_argument("--linear-url")
    parser.add_argument("--epic-id")
    parser.add_argument("--milestone-id")
    parser.add_argument("--metadata-json")
    parser.add_argument("--milestones-json")
    parser.add_argument("--reason")
    parser.add_argument("--event")
    args = parser.parse_args()
    if args.action == "hook":
        handle_claude_hook(args.event or "", json.load(sys.stdin))
        return
    if not args.run_id:
        parser.error("--run-id is required unless action is hook")
    client = MissionControlClient()

    if args.action == "register":
        result = client.register(
            run_id=args.run_id,
            name=args.name or args.run_id,
            description=args.description or "",
            **{key: value for key, value in {
                "linear_url": args.linear_url,
                "epic_id": args.epic_id,
                "milestone_id": args.milestone_id,
            }.items() if value is not None},
        )
    elif args.action == "block":
        result = client.block(run_id=args.run_id, reason=args.reason or "blocked")
    elif args.action == "complete":
        result = client.complete(run_id=args.run_id, progress=args.progress or 100)
    elif args.action == "fail":
        result = client.fail(run_id=args.run_id, reason=args.reason or "failed")
    else:
        fields = {
            "name": args.name,
            "description": args.description,
            "current_task": args.current_task,
            "epic_id": args.epic_id,
            "milestone_id": args.milestone_id,
            "linear_url": args.linear_url,
        }
        if args.metadata_json:
            fields["metadata"] = json.loads(args.metadata_json)
        if args.milestones_json:
            fields["milestones"] = json.loads(args.milestones_json)
        fields = {key: value for key, value in fields.items() if value is not None}
        result = client.update(
            run_id=args.run_id,
            status=args.status,
            progress=args.progress,
            event_type="mission.context.updated" if args.action == "context" else "run.updated",
            **fields,
        )
    print(json.dumps(result))


if __name__ == "__main__":
    main()
