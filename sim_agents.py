import requests
import time
import random
import json

AGENT_NAMES = ["Agent-Alpha", "Agent-Beta", "Worker-01", "Worker-02", "Researcher-X", "Coder-Prime", "Analyst-01", "Data-Scraper"]
STATUSES = ["Running", "Thinking", "Waiting", "Processing", "Success", "Idle"]

def simulate():
    print("Starting agent simulation... Press Ctrl+C to stop.")
    while True:
        agent_id = random.choice(AGENT_NAMES)
        status = random.choice(STATUSES)
        progress = random.randint(0, 100)
        
        payload = {
            "agent_id": agent_id,
            "status": status,
            "progress": progress
        }
        
        try:
            response = requests.post("http://localhost:8080/heartbeat", json=payload)
            print(f"Sent {agent_id}: {status} ({progress}%) - Status: {response.status_code}")
        except Exception as e:
            print(f"Error sending heartbeat: {e}")
            
        time.sleep(random.uniform(1.0, 4.0))

if __name__ == "__main__":
    simulate()
