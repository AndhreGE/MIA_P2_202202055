import { useEffect, useState } from 'react';
import Layout from './components/Layout.jsx';
import LoginPage from './pages/LoginPage.jsx';
import ConsolePage from './pages/ConsolePage.jsx';
import FileExplorerPage from './pages/FileExplorerPage.jsx';
import ReportsPage from './pages/ReportsPage.jsx';
import { getHealth, getMounts, getSession } from './api/miaApi.js';

function App() {
  const [page, setPage] = useState('login');
  const [health, setHealth] = useState(null);
  const [mounts, setMounts] = useState([]);
  const [session, setSession] = useState({ active: false });
  const [selectedId, setSelectedId] = useState('');
  const [globalError, setGlobalError] = useState('');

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
          <LoginPage
            session={session}
            mounts={mounts}
            selectedId={selectedId}
            setSelectedId={setSelectedId}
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