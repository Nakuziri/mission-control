import { useEffect, useRef, useState } from 'react';
import { AnimatePresence, motion } from 'framer-motion';
import { ArrowUpRight, Check, CheckCircle2, Circle, ChevronDown, CircleDot, Copy, ExternalLink, FolderOpen, ListChecks, X } from 'lucide-react';
import type { AgentStatus } from './AgentCard';
import type { MissionMilestone, MissionTask } from '../types/contracts';

interface MissionDrawerProps {
  mission: AgentStatus | null;
  isOpen: boolean;
  onClose: () => void;
}

export const MissionDrawer = ({ mission, isOpen, onClose }: MissionDrawerProps) => {
  const closeButtonRef = useRef<HTMLButtonElement>(null);
  const [milestonesOpen, setMilestonesOpen] = useState(false);
  const [expandedMilestones, setExpandedMilestones] = useState<Set<string>>(new Set());
  const [pathCopied, setPathCopied] = useState(false);

  useEffect(() => {
    if (!isOpen) return;
    closeButtonRef.current?.focus();
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') onClose();
    };
    document.addEventListener('keydown', onKeyDown);
    return () => document.removeEventListener('keydown', onKeyDown);
  }, [isOpen, onClose]);

  useEffect(() => {
    setMilestonesOpen(false);
    setExpandedMilestones(new Set());
    setPathCopied(false);
  }, [mission?.name]);

  return (
    <AnimatePresence>
      {isOpen && mission && (
        <div className="drawer-layer">
          <motion.button
            type="button"
            className="drawer-backdrop"
            aria-label="Close mission details"
            onClick={onClose}
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
          />
          <motion.aside
            className="mission-drawer"
            role="dialog"
            aria-modal="true"
            aria-labelledby="drawer-title"
            initial={{ x: '100%' }}
            animate={{ x: 0 }}
            exit={{ x: '100%' }}
            transition={{ type: 'spring', stiffness: 330, damping: 32, mass: 0.8 }}
          >
            <div className="drawer-header">
              <div>
                <p className="drawer-kicker">Mission details</p>
                <h2 id="drawer-title">{mission.name}</h2>
              </div>
              <button ref={closeButtonRef} type="button" className="icon-button" onClick={onClose} aria-label="Close mission details">
                <X size={18} />
              </button>
            </div>

            <div className="drawer-scroll">
              <div className={`drawer-status status-badge--${mission.status}`}><CheckCircle2 size={15} /> {mission.status}</div>

              <section className="drawer-section drawer-progress-section">
                <div className="drawer-section-label"><span>Current progress</span><strong>{mission.progress}%</strong></div>
                <div className="progress-track progress-track--large"><motion.span className="progress-fill" initial={{ width: 0 }} animate={{ width: `${mission.progress}%` }} /></div>
              </section>

              <section className="drawer-section">
                <p className="drawer-section-label">Summary</p>
                <p className="drawer-description">{mission.description || 'No mission description has been provided.'}</p>
              </section>

              <WorkspacePath path={mission.metadata.project_dir} copied={pathCopied} onCopy={async () => {
                if (!mission.metadata.project_dir) return;
                await navigator.clipboard?.writeText(mission.metadata.project_dir);
                setPathCopied(true);
                window.setTimeout(() => setPathCopied(false), 1800);
              }} />

              <section className="drawer-section">
                <p className="drawer-section-label">Linked context</p>
                <div className="detail-list">
                  <DetailRow label="Epic" value={mission.epicId || 'Not linked'} />
                  <DetailRow label="Milestone" value={mission.milestoneId || 'Not linked'} />
                  <DetailRow label="Last update" value={mission.lastUpdated || 'Awaiting first pulse'} />
                </div>
              </section>

              <MilestoneOutline
                milestones={mission.milestones}
                open={milestonesOpen}
                onToggle={() => setMilestonesOpen((current) => !current)}
                expanded={expandedMilestones}
                onToggleMilestone={(id) => setExpandedMilestones((current) => {
                  const next = new Set(current);
                  if (next.has(id)) next.delete(id); else next.add(id);
                  return next;
                })}
              />

              <section className="drawer-section">
                <p className="drawer-section-label">Metadata</p>
                <div className="metadata-list">
                  {Object.entries(mission.metadata).length > 0 ? Object.entries(mission.metadata).map(([key, value]) => (
                    <div className="metadata-row" key={key}><span>{key}</span><strong>{String(value)}</strong></div>
                  )) : <p className="muted-copy">No metadata attached.</p>}
                </div>
              </section>
            </div>

            <div className="drawer-footer">
              <a className="drawer-link" href={mission.linearUrl || '#'} target="_blank" rel="noreferrer" aria-disabled={!mission.linearUrl} onClick={(event) => { if (!mission.linearUrl) event.preventDefault(); }}>
                <ExternalLink size={15} /> Open Linear context <ArrowUpRight size={15} />
              </a>
            </div>
          </motion.aside>
        </div>
      )}
    </AnimatePresence>
  );
};

const statusIcon = (status: string) => status === 'complete'
  ? <CheckCircle2 size={15} />
  : status === 'active'
    ? <CircleDot size={15} />
    : <Circle size={15} />;

const MilestoneOutline = ({
  milestones,
  open,
  onToggle,
  expanded,
  onToggleMilestone,
}: {
  milestones: MissionMilestone[];
  open: boolean;
  onToggle: () => void;
  expanded: Set<string>;
  onToggleMilestone: (id: string) => void;
}) => {
  const completed = milestones.filter((milestone) => milestone.status === 'complete').length;

  return (
    <section className="drawer-section milestone-outline">
      <button type="button" className="milestone-summary" onClick={onToggle} aria-expanded={open}>
        <span className="milestone-summary-icon"><ListChecks size={16} /></span>
        <span className="milestone-summary-copy">
          <strong>{milestones.length} {milestones.length === 1 ? 'milestone' : 'milestones'}</strong>
          <small>{milestones.length ? `${completed} complete · expand to inspect delivery` : 'No milestone plan attached yet'}</small>
        </span>
        <ChevronDown className={`disclosure-chevron${open ? ' is-open' : ''}`} size={17} />
      </button>

      <AnimatePresence initial={false}>
        {open && (
          <motion.div className="milestone-list" initial={{ height: 0, opacity: 0 }} animate={{ height: 'auto', opacity: 1 }} exit={{ height: 0, opacity: 0 }} transition={{ duration: 0.24, ease: [0.16, 1, 0.3, 1] }}>
            {milestones.length ? milestones.map((milestone) => (
              <MilestoneRow key={milestone.id} milestone={milestone} open={expanded.has(milestone.id)} onToggle={() => onToggleMilestone(milestone.id)} />
            )) : <p className="milestone-empty">Milestones will appear here when the orchestrator registers the plan.</p>}
          </motion.div>
        )}
      </AnimatePresence>
    </section>
  );
};

const MilestoneRow = ({ milestone, open, onToggle }: { milestone: MissionMilestone; open: boolean; onToggle: () => void }) => (
  <div className={`milestone-row${milestone.status === 'complete' ? ' milestone-row--complete' : ''}`}>
    <button type="button" className="milestone-row-trigger" onClick={onToggle} aria-expanded={open}>
      <span className={`milestone-status milestone-status--${milestone.status}`}>{statusIcon(milestone.status)}</span>
      <span className="milestone-row-copy">
        <strong>{milestone.name}</strong>
        <small>{milestone.tasks.length} {milestone.tasks.length === 1 ? 'ticket' : 'tickets'} · {Math.round(milestone.progress)}%</small>
      </span>
      <ChevronDown className={`disclosure-chevron${open ? ' is-open' : ''}`} size={15} />
    </button>
    <div className="milestone-progress-track"><span style={{ width: `${Math.max(0, Math.min(100, milestone.progress))}%` }} /></div>
    <AnimatePresence initial={false}>
      {open && (
        <motion.div className="ticket-list" initial={{ height: 0, opacity: 0 }} animate={{ height: 'auto', opacity: 1 }} exit={{ height: 0, opacity: 0 }} transition={{ duration: 0.2, ease: [0.16, 1, 0.3, 1] }}>
          {milestone.tasks.length ? milestone.tasks.map((task) => <TicketRow key={task.id} task={task} />) : <p className="milestone-empty">No tickets attached.</p>}
        </motion.div>
      )}
    </AnimatePresence>
  </div>
);

const TicketRow = ({ task }: { task: MissionTask }) => (
  <div className="ticket-row">
    <span className={`ticket-status ticket-status--${task.status}`}>{statusIcon(task.status)}</span>
    <span className="ticket-copy"><strong>{task.title}</strong><small>{task.status === 'complete' ? 'Completed' : task.status}</small></span>
    {task.linearUrl && <a href={task.linearUrl} target="_blank" rel="noreferrer" className="ticket-link" aria-label={`Open ${task.title} in Linear`}><ExternalLink size={13} /></a>}
  </div>
);

const WorkspacePath = ({ path, copied, onCopy }: { path?: string; copied: boolean; onCopy: () => void }) => (
  <section className="drawer-section workspace-path-section">
    <div className="workspace-path-heading">
      <p className="drawer-section-label">Session workspace</p>
      <span className="workspace-path-caption">1:1 agent context</span>
    </div>
    <div className="workspace-path">
      <span className="workspace-path-icon"><FolderOpen size={15} /></span>
      <code title={path || 'No workspace directory reported'}>{path || 'No workspace directory reported'}</code>
      <button type="button" className="workspace-copy-button" onClick={onCopy} disabled={!path} aria-label={copied ? 'Workspace path copied' : 'Copy workspace path'}>
        {copied ? <Check size={14} /> : <Copy size={14} />}
      </button>
    </div>
  </section>
);

const DetailRow = ({ label, value }: { label: string; value: string }) => (
  <div className="detail-row"><span>{label}</span><strong>{value}</strong></div>
);
