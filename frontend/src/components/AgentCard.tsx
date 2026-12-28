import { ArrowUpRight, CircleDot, Clock3, ExternalLink } from 'lucide-react';
import { motion } from 'framer-motion';
import type { MissionMilestone } from '../types/contracts';

export type AgentStatus = {
  name: string;
  description: string;
  status: 'active' | 'blocked' | 'complete' | 'registered';
  progress: number;
  epicId: string;
  milestoneId: string;
  linearUrl: string;
  metadata: Record<string, string>;
  milestones: MissionMilestone[];
  lastUpdated: string;
};

interface AgentCardProps {
  mission: AgentStatus;
  archived?: boolean;
  onSelect?: (mission: AgentStatus) => void;
  index?: number;
}

const statusLabels: Record<AgentStatus['status'], string> = {
  active: 'Running',
  blocked: 'Blocked',
  complete: 'Complete',
  registered: 'Registered',
};

export const AgentCard = ({ mission, archived, onSelect, index = 0 }: AgentCardProps) => {
  const progress = Math.max(0, Math.min(100, mission.progress));
  const updated = mission.lastUpdated && !mission.lastUpdated.startsWith('0001')
    ? new Intl.DateTimeFormat(undefined, { hour: 'numeric', minute: '2-digit' }).format(new Date(mission.lastUpdated))
    : 'Awaiting pulse';
  const completeMilestones = mission.milestones.filter((milestone) => milestone.status === 'complete').length;

  return (
    <motion.button
      type="button"
      className={`mission-card${archived ? ' mission-card--archived' : ''}`}
      onClick={() => onSelect?.(mission)}
      initial={{ opacity: 0, y: 14 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ delay: index * 0.06, duration: 0.35, ease: [0.22, 1, 0.36, 1] }}
      whileTap={{ scale: 0.985 }}
      aria-label={`Open details for ${mission.name}`}
    >
      <div className="card-topline">
        <span className={`status-badge status-badge--${mission.status}`}><CircleDot size={12} /> {statusLabels[mission.status]}</span>
        <ArrowUpRight className="card-arrow" size={17} aria-hidden="true" />
      </div>

      <div className="card-title-row">
        <div className="mission-avatar" aria-hidden="true">{mission.name.slice(0, 1).toUpperCase()}</div>
        <div className="mission-title-wrap">
          <h3>{mission.name}</h3>
          <p>{mission.description}</p>
        </div>
      </div>

      <div className="progress-block">
        <div className="progress-label"><span>Progress</span><strong>{progress}%</strong></div>
        <div className="progress-track" role="progressbar" aria-valuenow={progress} aria-valuemin={0} aria-valuemax={100} aria-label={`${mission.name} progress`}>
          <motion.span className="progress-fill" initial={{ width: 0 }} animate={{ width: `${progress}%` }} transition={{ duration: 0.7, delay: index * 0.06 + 0.12 }} />
        </div>
      </div>

      <div className="card-footer">
        <span className="card-meta"><ExternalLink size={13} /> {mission.epicId || 'No epic linked'}</span>
        <span className="card-meta"><Clock3 size={13} /> {mission.milestones.length ? `${completeMilestones}/${mission.milestones.length} milestones` : updated}</span>
      </div>
    </motion.button>
  );
};
