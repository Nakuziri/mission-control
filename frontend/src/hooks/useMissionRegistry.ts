import { useState, useEffect } from 'react';
import type { MissionMilestone } from '../types/contracts';

/**
 * Real-time mission registry using SSE and initial fetch.
 * Handles the 'Pulse' mechanism where agents push updates to the UI.
 */

const BACKEND_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

const legacyStatus = (value: string): MissionMilestone['status'] => {
  const status = value.toLowerCase();
  if (status.includes('merged') || status.includes('complete')) return 'complete';
  if (status.includes('blocked') || status.includes('gating')) return 'blocked';
  if (status.includes('progress') || status.includes('active')) return 'active';
  return 'pending';
};

const legacyMilestones = (metadata: Record<string, any>, currentMilestoneId: string): MissionMilestone[] => {
  return Object.entries(metadata)
    .filter(([key, value]) => key.toLowerCase().startsWith('milestone_') && typeof value === 'string')
    .sort(([left], [right]) => left.localeCompare(right, undefined, { numeric: true }))
    .map(([key, value]) => {
      const parts = value.split(' | ').map((part: string) => part.trim());
      const count = parts[2]?.match(/(\d+)\s*\/\s*(\d+)/);
      const milestoneId = parts[3] || key;
      const taskText = parts.slice(4).join(' | ');
      const tasks = taskText
        ? taskText.split(/;\s+(?=[A-Z]+-\d+\s)/).map((raw: string, index: number) => {
            const match = raw.match(/^(?:[A-Z]+-\d+\s+)?([A-Z]+-\d+)\s+\[([^\]]+)\]\s*(.*)$/);
            const status = match ? legacyStatus(match[2]) : 'pending';
            return {
              id: match?.[1] || `${key}-task-${index + 1}`,
              title: match?.[3] || raw,
              status,
              progress: status === 'complete' ? 100 : 0,
            };
          })
        : [];
      const progress = count ? (Number(count[1]) / Math.max(1, Number(count[2]))) * 100 : (tasks.length ? (tasks.filter((task: { status: string }) => task.status === 'complete').length / tasks.length) * 100 : 0);
      return {
        id: milestoneId,
        name: parts.slice(0, 2).filter(Boolean).join(' · ') || milestoneId,
        status: currentMilestoneId === milestoneId ? 'active' : progress === 100 ? 'complete' : 'pending',
        progress,
        tasks,
      };
    });
};

const normalizeMission = (m: any) => ({
  name: m.name || m.mission_name || m.agent_id,
  description: m.description || '',
  status: m.status || 'registered',
  progress: Number(m.progress || 0),
  epicId: m.epic_id || m.epicId || '',
  milestoneId: m.milestone_id || m.milestoneId || '',
  linearUrl: m.linear_url || m.linearUrl || '',
  metadata: m.metadata || {},
  milestones: (m.milestones?.length ? m.milestones : legacyMilestones(m.metadata || {}, m.milestone_id || m.milestoneId || '')).map((milestone: any): MissionMilestone => ({
    id: milestone.id || milestone.milestone_id || milestone.name,
    name: milestone.name || milestone.id || 'Untitled milestone',
    status: milestone.status || 'pending',
    progress: Number(milestone.progress || 0),
    tasks: (milestone.tasks || []).map((task: any) => ({
      id: task.id || task.task_id || task.title,
      title: task.title || task.name || 'Untitled ticket',
      description: task.description || '',
      status: task.status || 'pending',
      progress: Number(task.progress || 0),
      linearUrl: task.linear_url || task.linearUrl || '',
      updatedAt: task.updated_at || task.updatedAt || '',
    })),
    updatedAt: milestone.updated_at || milestone.updatedAt || '',
  })),
  lastUpdated: m.last_updated || m.lastUpdated || '',
});

export const useMissionRegistry = () => {
  const [missions, setMissions] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // 1. Initial Fetch
  useEffect(() => {
    fetch(`${BACKEND_URL}/registries`)
      .then(res => {
        if (!res.ok) {
          throw new Error(`HTTP Error ${res.status}: ${res.statusText}`);
        }
        return res.json();
      })
      .then(data => {
        setMissions(data.map(normalizeMission));
        setLoading(false);
      })
      .catch(err => {
        console.error('Initial fetch failed:', err);
        setError(`Failed to load missions: ${err.message || 'Check CORS/Network'}`);
        setLoading(false);
      });
  }, []);

  // 2. SSE Subscription
  useEffect(() => {
    const eventSource = new EventSource(`${BACKEND_URL}/events`);

    eventSource.onopen = () => {
      console.log('Connected to Mission Control Pulse stream');
    };

    eventSource.onmessage = (event) => {
      try {
        const payload = JSON.parse(event.data);
        const updates = Array.isArray(payload) ? payload : [payload];
        setMissions((prev) => {
          const updated = [...prev];
          for (const raw of updates) {
            const mission = normalizeMission(raw);
            const index = updated.findIndex((m) => m.name === mission.name);
            if (index > -1) updated[index] = { ...updated[index], ...mission };
            else if (mission.name) updated.push(mission);
          }
          return updated;
        });
      } catch (err) {
        console.error('Failed to parse pulse:', err);
      }
    };

    eventSource.onerror = (err) => {
      console.error('SSE Connection Error:', err);
      setError(`Failed to connect to real-time stream. Check if the backend is reachable at ${BACKEND_URL}`);
      eventSource.close();
    };

    return () => {
      eventSource.close();
    };
  }, []);

  return {
    missions,
    loading,
    error,
  };
};
