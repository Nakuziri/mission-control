# missionctl client

Small agent-agnostic lifecycle client for Mission Control. It uses the same HTTP protocol regardless of whether the caller is Claude Code, Codex, Hermes, or a custom agent.

```bash
pip install -e ./agent-client
export MISSION_CONTROL_URL=http://100.77.65.9:18080
export MISSION_CONTROL_AGENT_ID=claude-session-01
export MISSION_CONTROL_AGENT_TYPE=claude

missionctl register --run-id run-123 --name "API migration"
missionctl update --run-id run-123 --status active --progress 35 --current-task "Updating routes"
missionctl block --run-id run-123 --reason "Waiting for database credentials"
missionctl complete --run-id run-123
```

Mission Control models one run as the orchestrating agent session. Keep milestone and ticket breakdowns inside that run; subagents should report activity against the parent run rather than registering their own runs.

Optional Linear context is attached at registration:

```bash
export MISSION_CONTROL_LINEAR_URL=https://linear.app/acme/issue/ENG-123
export MISSION_CONTROL_EPIC_ID=ENG-100
export MISSION_CONTROL_MILESTONE_ID=ENG-120
```

For Claude task-hook tracking, seed the milestone plan as JSON before starting the session:

```bash
export MISSION_CONTROL_MILESTONES_JSON='[{"id":"auth","name":"Auth system","status":"pending","progress":0,"tasks":[]}]'
```

For Python hooks:

```python
from missionctl import MissionControlClient

mc = MissionControlClient(agent_id="hermes-session-01", agent_type="hermes")
mc.register(run_id="run-123", name="API migration")
mc.update(run_id="run-123", status="active", progress=35, current_task="Updating routes")
mc.block(run_id="run-123", reason="Needs a human to approve the staging deploy")
```

The Claude `Stop` hook promotes explicit human-waiting language to `blocked`. Set `MISSION_CONTROL_HUMAN_BLOCKED=1` when the agent has a deterministic external signal that human input is required.
