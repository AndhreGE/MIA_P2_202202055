import { useEffect, useState } from 'react';
import Layout from './components/Layout.jsx';
import LoginPage from './pages/LoginPage.jsx';
import ConsolePage from './pages/ConsolePage.jsx';
import FileExplorerPage from './pages/FileExplorerPage.jsx';
import ReportsPage from './pages/ReportsPage.jsx';
import DiskPage from './pages/DiskPage.jsx';
import PartitionsPage from './pages/PartitionsPage.jsx';
import { getHealth, getMounts, getSession } from './api/miaApi.js';

const DISKS_STORAGE_KEY = 'mia_proyecto2_disks';

function loadStoredDisks() {
  try {
    const raw = localStorage.getItem(DISKS_STORAGE_KEY);

    if (!raw) {
      return [];
    }

    const parsed = JSON.parse(raw);

    if (!Array.isArray(parsed)) {
      return [];
    }

    return parsed.filter((item) => item && typeof item.path === 'string');
  } catch {
    return [];
  }
}

function saveStoredDisks(disks) {
  localStorage.setItem(DISKS_STORAGE_KEY, JSON.stringify(disks));
}

function App() {
  const [page, setPage] = useState('disk');
  const [health, setHealth] = useState(null);
  const [mounts, setMounts] = useState([]);
  const [session, setSession] = useState({ active: false });
  const [selectedId, setSelectedId] = useState('');
  const [globalError, setGlobalError] = useState('');

  const [disks, setDisks] = useState(() => loadStoredDisks());
  const [selectedDisk, setSelectedDisk] = useState(() => {
    const stored = loadStoredDisks();
    return stored.length > 0 ? stored[0].path : '';
  });

  function addDiskPath(path) {
    const cleanPath = String(path || '').trim();

    if (cleanPath === '') {
      return;
    }

    setDisks((previous) => {
      const exists = previous.some((disk) => disk.path === cleanPath);

      if (exists) {
        return previous;
      }

      const next = [
        ...previous,
        {
          path: cleanPath,
          createdAt: new Date().toLocaleString()
        }
      ];

      saveStoredDisks(next);

      return next;
    });

    setSelectedDisk(cleanPath);
  }

  function removeDiskPath(path) {
    const cleanPath = String(path || '').trim();

    setDisks((previous) => {
      const next = previous.filter((disk) => disk.path !== cleanPath);
      saveStoredDisks(next);

      return next;
    });

    if (selectedDisk === cleanPath) {
      setSelectedDisk('');
    }
  }

  async function refreshGlobalData() {
    setGlobalError('');

    try {
      const [healthResponse, mountsResponse, sessionResponse] = await Promise.all([
        getHealth(),
        getMounts(),
        getSession()
      ]);

      setHealth(healthResponse);
      setMounts(mountsResponse.data || []);
      setSession(sessionResponse.data || { active: false });

      const mountedList = mountsResponse.data || [];

      if (sessionResponse.data?.active) {
        setSelectedId(sessionResponse.data.id);
      } else if (!selectedId && mountedList.length > 0) {
        setSelectedId(mountedList[0].id);
      }
    } catch (err) {
      setHealth(null);
      setGlobalError(err.message);
    }
  }

  useEffect(() => {
    refreshGlobalData();
  }, []);

  function renderPage() {
    switch (page) {
      case 'disk':
        return (
          <DiskPage
            disks={disks}
            selectedDisk={selectedDisk}
            setSelectedDisk={setSelectedDisk}
            addDiskPath={addDiskPath}
            removeDiskPath={removeDiskPath}
            refreshGlobalData={refreshGlobalData}
          />
        );

      case 'partitions':
        return (
          <PartitionsPage
            selectedDisk={selectedDisk}
            mounts={mounts}
            selectedId={selectedId}
            setSelectedId={setSelectedId}
            refreshGlobalData={refreshGlobalData}
          />
        );

      case 'login':
        return (
          <LoginPage
            session={session}
            mounts={mounts}
            selectedId={selectedId}
            setSelectedId={setSelectedId}
            refreshGlobalData={refreshGlobalData}
          />
        );

      case 'console':
        return <ConsolePage refreshGlobalData={refreshGlobalData} />;

      case 'explorer':
        return <FileExplorerPage selectedId={selectedId} />;

      case 'reports':
        return <ReportsPage selectedId={selectedId} />;

      default:
        return (
          <DiskPage
            disks={disks}
            selectedDisk={selectedDisk}
            setSelectedDisk={setSelectedDisk}
            addDiskPath={addDiskPath}
            removeDiskPath={removeDiskPath}
            refreshGlobalData={refreshGlobalData}
          />
        );
    }
  }

  return (
    <Layout
      page={page}
      setPage={setPage}
      health={health}
      session={session}
      mounts={mounts}
      selectedId={selectedId}
      setSelectedId={setSelectedId}
      refreshGlobalData={refreshGlobalData}
      disks={disks}
      selectedDisk={selectedDisk}
      setSelectedDisk={setSelectedDisk}
    >
      {globalError && (
        <div className="global-error">
          No se pudo conectar con el backend: {globalError}
        </div>
      )}

      {renderPage()}
    </Layout>
  );
}

export default App;