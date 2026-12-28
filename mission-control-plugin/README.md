# Mission Control Claude plugin

This is a separate user-level plugin. It does not modify or depend on the `agent-kit` plugin. It observes Claude lifecycle hooks and emits normalized Mission Control updates through the standalone `missionctl` client.

## Operating model

Mission Control has one top-level run per orchestrating agent session. The run represents the whole mission, not each implementation area. Organize the work inside that run as milestones and tickets/tasks—for example `Auth`, `Connections`, `Wiring`, and `UI`—and report the active ticket as progress on the parent run.

Subagents are workers inside the orchestrator's run. Their hook events update the parent run's activity and must not register new top-level runs. The plugin treats `session_id` as the run owner and uses Claude's `agent_id` only to label delegated activity.

The plugin is telemetry, not a task planner. The orchestrator should create or maintain the milestone/ticket structure and explicitly report meaningful task transitions. Use `current_task` for the active ticket and the run description/metadata for mission context.

## Updating a run

Registration is idempotent and intended for startup/resume reconciliation. To change mission details after registration, use a partial update or the bulk context update; neither replaces fields you omit:

```bash
missionctl update --run-id "$RUN_ID" --progress 60 --current-task "Wiring the auth callback"

missionctl context --run-id "$RUN_ID" \
  --name "Integration setup" \
  --description "Auth, connections, wiring, and UI" \
  --linear-url "https://linear.app/acme/issue/ENG-123" \
  --epic-id ENG-100 \
  --milestone-id ENG-120 \
  --metadata-json '{"owner":"naku"}' \
  --milestones-json '[{"id":"auth","name":"Auth system","status":"active","progress":50,"tasks":[]}]'
```

Agents can call the equivalent Python methods `update(...)` and `update_details(...)` on `MissionControlClient`. Use `update_details` for context fields; use `update` for progress and activity.

Configure the client before enabling the plugin:

```bash
export PATH="$HOME/.local/bin:$PATH"
export MISSION_CONTROL_URL=http://100.77.65.9:18080
```

Set Linear context when registering a run so the Mission Control drawer can open it:

```bash
export MISSION_CONTROL_LINEAR_URL=https://linear.app/acme/issue/ENG-123
export MISSION_CONTROL_EPIC_ID=ENG-100
export MISSION_CONTROL_MILESTONE_ID=ENG-120
```

Or provide it directly with `missionctl register` using `--linear-url`, `--epic-id`, and `--milestone-id`. The Linear URL is intentionally explicit; a generic Claude session cannot reliably infer the correct Linear context.

To let the Claude task hooks populate the expandable milestone/ticket view, seed the plan when the session starts:

```bash
export MISSION_CONTROL_MILESTONES_JSON='[{"id":"auth","name":"Auth system","status":"pending","progress":0,"tasks":[]},{"id":"ui","name":"Mission UI","status":"pending","progress":0,"tasks":[]}]'
```

`TaskCreated` and `TaskCompleted` then add or complete tickets under the active milestone. Set `MISSION_CONTROL_MILESTONE_ID` when a task belongs to a specific milestone.

The plugin deliberately leaves session completion explicit. A stopped Claude session is marked active with a waiting state; use `missionctl complete` or `missionctl fail` when the run's actual outcome is known.

When Claude explicitly says it needs a person, approval, or manual intervention, the `Stop` hook marks the run `blocked` and records the assistant's message as the blocker. For deterministic control, set `MISSION_CONTROL_HUMAN_BLOCKED=1` for the hook environment or call `missionctl block --run-id "$RUN_ID" --reason "..."` directly.
