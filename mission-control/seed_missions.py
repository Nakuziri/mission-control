import requests
import json
import time

URL = "http://100.68.181.99:8080/register"

missions = [
    {
        "name": "Neural-Mapper",
        "description": "Mapping neural connections for LLM inference",
        "status": "active",
        "progress": 72,
        "epic_id": "EP-201",
        "milestone_id": "MS-12",
        "linear_url": "https://linear.app/m1",
        "metadata": {"priority": "high"}
    },
    {
        "name": "Data-Purifier",
        "description": "Cleaning noisy telemetry from IoT devices",
        "status": "blocked",
        "progress": 30,
        "epic_id": "EP-202",
        "milestone_id": "MS-14",
        "linear_url": "https://linear.app/m2",
        "metadata": {"owner": "team-alpha"}
    },
    {
        "name": "Legacy-Bridge",
        "description": "Migrating SOAP to RESTful APIs",
        "status": "complete",
        "progress": 100,
        "epic_id": "EP-203",
        "milestone_id": "MS-15",
        "linear_url": "https://linear.app/m3",
        "metadata": {"status": "archived"}
    },
    {
        "name": "UI-Refactor",
        "description": "Implementing Shadcn UI and Framer Motion",
        "status": "registered",
        "progress": 0,
        "epic_id": "EP-204",
        "milestone_id": "MS-16",
        "linear_url": "https://linear.app/m4",
        "metadata": {"priority": "low"}
    },
    {
        "name": "Security-Probe",
        "description": "Automated penetration testing of VPC",
        "status": "active",
        "progress": 12,
        "epic_id": "EP-205",
        "milestone_id": "MS-17",
        "linear_url": "https://linear.app/m5",
        "metadata": {"priority": "critical"}
    }
]

for m in missions:
    print(f"Registering {m['name']}...")
    response = requests.post(URL, json=m)
    print(f"Response: {response.json()}")
    time.sleep(0.5)
