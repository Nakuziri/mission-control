import { z } from 'zod';

/**
 * The Mission Control Registry & Pulse Contract.
 * This ensures that the frontend always receives a deterministic shape
 * regardless of which agent is sending the pulse.
 */

export const WorkContextSchema = z.object({
  agent_id: z.string(),
  mission_name: z.string(),
  description: z.string(),
  epic_id: z.string(),
  milestone_ids: z.array(z.string()),
  linear_url: z.string().url(),
  metadata: z.record(z.string(), z.any()).optional(),
});

export const WorkUpdateSchema = z.object({
  agent_id: z.string(),
  status: z.enum(['active', 'blocked', 'complete', 'registered']),
  progress: z.number().min(0).max(100),
  blocker_msg: z.string().optional(),
  ticket_snapshot: z.object({
    epic_name: z.string(),
    milestones: z.array(z.string()),
    current_tasks: z.array(z.string()),
    completed_tasks: z.array(z.string()),
    reference_labels: z.array(z.string()).optional(),
  }),
});

export type WorkContext = z.infer<typeof WorkContextSchema>;
export type WorkUpdate = z.infer<typeof WorkUpdateSchema>;

export type SnapshotData = {
  epicName: string;
  milestones: string[];
  currentTasks: string[];
  completedTasks: string[];
  referenceLabels: string[];
};

export type MissionTask = {
  id: string;
  title: string;
  description?: string;
  status: 'pending' | 'active' | 'blocked' | 'complete' | 'registered' | string;
  progress: number;
  linearUrl?: string;
  updatedAt?: string;
};

export type MissionMilestone = {
  id: string;
  name: string;
  status: 'pending' | 'active' | 'blocked' | 'complete' | 'registered' | string;
  progress: number;
  tasks: MissionTask[];
  updatedAt?: string;
};
