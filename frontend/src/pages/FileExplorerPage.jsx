import { useEffect, useState } from 'react';
import { listDirectory, readFile } from '../api/miaApi.js';

function buildBreadcrumbs(path) {
  if (!path || path === '/') {
    return [{ label: '/', path: '/' }];
  }

  const parts = path.split('/').filter(Boolean);
  const breadcrumbs = [{ label: '/', path: '/' }];

  let current = '';

  for (const part of parts) {
    current += `/${part}`;
    breadcrumbs.push({
      label: part,
      path: current
    });
  }

  return breadcrumbs;
}

function FileExplorerPage({ selectedId }) {
  const [currentPath, setCurrentPath] = useState('/');
  const [listing, setListing] = useState(null);
  const [selectedFile, setSelectedFile] = useState(null);
  const [customPath, setCustomPath] = useState('/');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function loadDirectory(path = '/') {
    if (!selectedId) {
      setError('Debe seleccionar una partición montada.');
      return;
    }

    setLoading(true);
    setError('');
    setSelectedFile(null);

    try {
      const response = await listDirectory(selectedId, path);
      setListing(response.data);
      setCurrentPath(response.data.path);
      setCustomPath(response.data.path);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  async function openFile(path) {
    if (!selectedId) {
      setError('Debe seleccionar una partición montada.');
      return;
    }

    setLoading(true);
    setError('');

    try {
      const response = await readFile(selectedId, path);
      setSelectedFile(response.data.file);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  function handleCustomPath(event) {
    event.preventDefault();
    loadDirectory(customPath);
  }

  useEffect(() => {
    if (selectedId) {
      loadDirectory('/');
    }
  }, [selectedId]);

  const breadcrumbs = buildBreadcrumbs(currentPath);

  return (
    <section className="page">
      <div className="page-header">
        <h2>Explorador de archivos</h2>
        <p>Navega carpetas y visualiza archivos dentro del sistema EXT2.</p>
      </div>

      {!selectedId && (
        <div className="info-box warning">
          Selecciona una partición montada desde el panel izquierdo.
        </div>
      )}

      <div className="card">
        <form className="path-bar" onSubmit={handleCustomPath}>
          <input
            value={customPath}
            onChange={(event) => setCustomPath(event.target.value)}
            placeholder="/"
          />
          <button type="submit" disabled={loading || !selectedId}>
            Ir
          </button>
          <button
            type="button"
            disabled={loading || !selectedId}
            onClick={() => loadDirectory(currentPath)}
          >
            Refrescar
          </button>
        </form>

        <div className="breadcrumbs">
          {breadcrumbs.map((item, index) => (
            <button key={item.path} onClick={() => loadDirectory(item.path)}>
              {item.label}
              {index < breadcrumbs.length - 1 ? ' /' : ''}
            </button>
          ))}
        </div>

        {error && <pre className="output error">{error}</pre>}

        {loading && <p>Cargando...</p>}

        {listing && (
          <>
            <div className="directory-meta">
              <span>Ruta: {listing.path}</span>
              <span>Inodo: {listing.inode}</span>
              <span>Total: {listing.total}</span>
            </div>

            <div className="table-wrapper">
              <table>
                <thead>
                  <tr>
                    <th>Nombre</th>
                    <th>Tipo</th>
                    <th>Inodo</th>
                    <th>Tamaño</th>
                    <th>Permisos</th>
                    <th>UID</th>
                    <th>GID</th>
                  </tr>
                </thead>

                <tbody>
                  {listing.entries.map((entry) => (
                    <tr key={`${entry.path}-${entry.inodeIndex}`}>
                      <td>
                        <button
                          className={entry.type === 'folder' ? 'link-button folder' : 'link-button file'}
                          onClick={() =>
                            entry.type === 'folder'
                              ? loadDirectory(entry.path)
                              : openFile(entry.path)
                          }
                        >
                          {entry.type === 'folder' ? '📁' : '📄'} {entry.name}
                        </button>
                      </td>
                      <td>{entry.type}</td>
                      <td>{entry.inodeIndex}</td>
                      <td>{entry.size}</td>
                      <td>{entry.permissions}</td>
                      <td>{entry.uid}</td>
                      <td>{entry.gid}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </>
        )}
      </div>

      {selectedFile && (
        <div className="card">
          <h3>Archivo seleccionado</h3>

          <div className="directory-meta">
            <span>Ruta: {selectedFile.path}</span>
            <span>Inodo: {selectedFile.inode}</span>
            <span>Tamaño: {selectedFile.size}</span>
            <span>Permisos: {selectedFile.permissions}</span>
          </div>

          <pre className="file-content">{selectedFile.content}</pre>
        </div>
      )}
    </section>
  );
}

export default FileExplorerPage;