function Layout({
  children,
  page,
  setPage,
  health,
  session,
  mounts,
  selectedId,
  setSelectedId,
  refreshGlobalData,
  disks,
  selectedDisk,
  setSelectedDisk
}) {
  const pages = [
    { key: 'disk', label: 'Discos' },
    { key: 'partitions', label: 'Particiones' },
    { key: 'login', label: 'Login' },
    { key: 'console', label: 'Consola' },
    { key: 'explorer', label: 'Explorador' },
    { key: 'reports', label: 'Reportes' }
  ];

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand-icon">MIA</div>
          <div>
            <h1>Proyecto 2</h1>
            <p>EXT2 Web Visualizer</p>
          </div>
        </div>

        <nav className="nav">
          {pages.map((item) => (
            <button
              key={item.key}
              className={page === item.key ? 'nav-button active' : 'nav-button'}
              onClick={() => setPage(item.key)}
            >
              {item.label}
            </button>
          ))}
        </nav>

        <div className="sidebar-card">
          <h3>Backend</h3>
          <p className={health?.success ? 'status ok' : 'status bad'}>
            {health?.success ? 'Conectado' : 'Sin conexión'}
          </p>
        </div>

        <div className="sidebar-card">
          <h3>Disco seleccionado</h3>

          <select
            value={selectedDisk}
            onChange={(event) => setSelectedDisk(event.target.value)}
          >
            <option value="">Seleccione un disco</option>
            {disks.map((disk) => (
              <option key={disk.path} value={disk.path}>
                {disk.path}
              </option>
            ))}
          </select>
        </div>

        <div className="sidebar-card">
          <h3>Partición montada</h3>

          <select
            value={selectedId}
            onChange={(event) => setSelectedId(event.target.value)}
          >
            <option value="">Seleccione una partición</option>
            {mounts.map((mount) => (
              <option key={mount.id} value={mount.id}>
                {mount.id} - {mount.name}
              </option>
            ))}
          </select>

          <button className="small-button" onClick={refreshGlobalData}>
            Refrescar
          </button>
        </div>

        <div className="sidebar-card">
          <h3>Sesión</h3>
          {session?.active ? (
            <>
              <p>
                <strong>Usuario:</strong> {session.username}
              </p>
              <p>
                <strong>ID:</strong> {session.id}
              </p>
            </>
          ) : (
            <p>No hay sesión activa</p>
          )}
        </div>
      </aside>

      <main className="main-content">{children}</main>
    </div>
  );
}

export default Layout;