import { useState } from 'react';
import { MissionGrid } from './pages/MissionGrid';
import { MissionDrawer } from './components/MissionDrawer';

export default function App() {
  const [selectedMission, setSelectedMission] = useState<any>(null);
  const [isDrawerOpen, setIsDrawerOpen] = useState(false);

  const handleSelect = (mission: any) => {
    setSelectedMission(mission);
    setIsDrawerOpen(true);
  };

  const handleClose = () => {
    setIsDrawerOpen(false);
    setSelectedMission(null);
  };

  return (
    <div className="min-h-screen bg-slate-50">
      <MissionGrid onSelect={handleSelect} />
      {selectedMission && (
        <MissionDrawer
          mission={selectedMission}
          isOpen={isDrawerOpen}
          onClose={handleClose}
        />
      )}
    </div>
  );
}
