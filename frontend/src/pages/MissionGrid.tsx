import { Activity, Archive, ArrowUpRight, Radio, RefreshCw } from 'lucide-react';
import type { ReactNode } from 'react';
import { useMissionRegistry } from '../hooks/useMissionRegistry';
import { AgentCard, type AgentStatus } from '../components/AgentCard';

export const MissionGrid = ({ onSelect }: { onSelect: (mission: AgentStatus) => void }) => {
  const { missions, loading, error } = useMissionRegistry();
  const activeMissions = missions.filter((mission) => mission.status !== 'complete');
  const archivedMissions = missions.filter((mission) => mission.status === 'complete');

  if (loading) {
    return (
      <main className="workspace-shell" aria-busy="true">
        <div className="loading-state"><RefreshCw className="spin" size={18} /> Loading missions…</div>
      </main>
    );
  }

  if (error) {
    return (
      <main className="workspace-shell">
        <div className="error-state" role="alert">
          <strong>Mission stream unavailable</strong>
          <span>{error}</span>
        </div>
      </main>
    );
  }

  return (
    <main className="workspace-shell">
      <header className="topbar">
        <div className="brand-lockup">
          <div className="brand-mark" aria-hidden="true"><Activity size={17} strokeWidth={2.4} /></div>
          <div>
            <p className="brand-name">Mission Control</p>
            <p className="brand-context">Agent operations console</p>
          </div>
        </div>
        <div className="stream-status"><span className="status-pulse" aria-hidden="true" /> Live pulse stream</div>
      </header>

      <section className="overview-head" aria-labelledby="overview-title">
        <div>
          <p className="section-kicker">Operations / Overview</p>
          <h1 id="overview-title">Mission overview</h1>
          <p className="overview-copy">Track active agent runs, progress, and the latest delivery context.</p>
        </div>
        <div className="overview-stat" aria-label={`${activeMissions.length} active missions`}>
          <span className="stat-label">Active now</span>
          <strong>{String(activeMissions.length).padStart(2, '0')}</strong>
          <span className="stat-arrow"><ArrowUpRight size={16} /></span>
        </div>
      </section>

      <section className="mission-section" aria-labelledby="active-title">
        <div className="section-heading">
          <div>
            <div className="heading-line"><span className="heading-dot" /><h2 id="active-title">Active missions</h2></div>
            <p>Runs currently sending updates to the pulse stream.</p>
          </div>
          <span className="count-label">{activeMissions.length} {activeMissions.length === 1 ? 'run' : 'runs'}</span>
        </div>
        <div className="mission-grid">
          {activeMissions.map((mission, index) => (
            <AgentCard key={mission.name} mission={mission} onSelect={onSelect} index={index} />
          ))}
          {activeMissions.length === 0 && <EmptyState icon={<Radio size={18} />} text="No active missions currently running." />}
        </div>
      </section>

      <section className="mission-section archive-section" aria-labelledby="archive-title">
        <div className="section-heading">
          <div>
            <div className="heading-line"><Archive size={16} /><h2 id="archive-title">Archive</h2></div>
            <p>Completed runs retained for quick reference.</p>
          </div>
          <span className="count-label">{archivedMissions.length} complete</span>
        </div>
        <div className="mission-grid archive-grid">
          {archivedMissions.map((mission, index) => (
            <AgentCard key={mission.name} mission={mission} archived index={index} />
          ))}
          {archivedMissions.length === 0 && <EmptyState icon={<Archive size={18} />} text="Completed missions will appear here." />}
        </div>
      </section>

      <footer className="workspace-footer"><span /> Data updates automatically from the Mission Control backend</footer>
    </main>
  );
};

const EmptyState = ({ icon, text }: { icon: ReactNode; text: string }) => (
  <div className="empty-state"><span className="empty-icon">{icon}</span><span>{text}</span></div>
);
