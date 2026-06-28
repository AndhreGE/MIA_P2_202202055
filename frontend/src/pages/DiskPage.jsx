import { useState } from 'react';
import { executeCommand } from '../api/miaApi.js';

function quote(value) {
  return `"${String(value).replaceAll('"', '')}"`;
}

function DiskPage({
  disks,
  selectedDisk,
  setSelectedDisk,
  addDiskPath,
  removeDiskPath,
  refreshGlobalData
}) {
  const [size, setSize] = useState('20');
  const [unit, setUnit] = useState('M');
  const [fit, setFit] = useState('FF');
  const [path, setPath] = useState('./discos/frontend_test.dsk');
  const [manualPath, setManualPath] = useState('');
  const [output, setOutput] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleCreateDisk(event) {
    event.preventDefault();

    setOutput('');
    setError('');

    if (!size || Number(size) <= 0) {
      setError('El tamaño del disco debe ser mayor a 0.');
      return;
    }

    if (path.trim() === '') {
      setError('La ruta del disco es obligatoria.');
      return;
    }

    const command = `mkdisk -size=${size} -unit=${unit} -fit=${fit} -path=${quote(path)}`;

    try {
      setLoading(true);
      const response = await executeCommand(command);
      setOutput(response.output || response.message);

      addDiskPath(path);
      await refreshGlobalData();
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  async function handleDeleteDisk() {
    setOutput('');
    setError('');

    if (!selectedDisk) {
      setError('Debe seleccionar un disco para eliminar.');
      return;
    }

    const ok = window.confirm(`¿Seguro que deseas eliminar el disco?\n${selectedDisk}`);

    if (!ok) {
      return;
    }

    const command = `rmdisk -path=${quote(selectedDisk)}`;

    try {
      setLoading(true);
      const response = await executeCommand(command, 's\n');
      setOutput(response.output || response.message);

      removeDiskPath(selectedDisk);
      await refreshGlobalData();
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  function handleAddExistingDisk(event) {
    event.preventDefault();

    setOutput('');
    setError('');

    if (manualPath.trim() === '') {
      setError('Debes escribir la ruta del disco existente.');
      return;
    }

    addDiskPath(manualPath);
    setManualPath('');
    setOutput('Disco agregado a la lista local correctamente.');
  }

  return (
    <section className="page">
      <div className="page-header">
        <h2>Discos</h2>
        <p>Crea, elimina y selecciona discos para trabajar con sus particiones.</p>
      </div>

      <div className="grid two-columns">
        <div className="card">
          <h3>Crear disco</h3>

          <form className="form" onSubmit={handleCreateDisk}>
            <label>
              Tamaño
              <input
                type="number"
                min="1"
                value={size}
                onChange={(event) => setSize(event.target.value)}
              />
            </label>

            <label>
              Unidad
              <select value={unit} onChange={(event) => setUnit(event.target.value)}>
                <option value="K">KB</option>
                <option value="M">MB</option>
              </select>
            </label>

            <label>
              Fit
              <select value={fit} onChange={(event) => setFit(event.target.value)}>
                <option value="FF">First Fit</option>
                <option value="BF">Best Fit</option>
                <option value="WF">Worst Fit</option>
              </select>
            </label>

            <label>
              Ruta
              <input
                value={path}
                onChange={(event) => setPath(event.target.value)}
                placeholder="./discos/mi_disco.dsk"
              />
            </label>

            <button type="submit" disabled={loading}>
              {loading ? 'Procesando...' : 'Crear disco'}
            </button>
          </form>
        </div>

        <div className="card">
          <h3>Seleccionar disco</h3>

          <label className="form-label">
            Disco actual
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
          </label>

          <button
            className="danger-button full-width"
            onClick={handleDeleteDisk}
            disabled={loading || !selectedDisk}
          >
            Eliminar disco seleccionado
          </button>

          <form className="form add-existing-form" onSubmit={handleAddExistingDisk}>
            <label>
              Agregar disco existente a la lista
              <input
                value={manualPath}
                onChange={(event) => setManualPath(event.target.value)}
                placeholder="./discos/disco_existente.dsk"
              />
            </label>

            <button type="submit">Agregar ruta</button>
          </form>
        </div>
      </div>

      <div className="card">
        <h3>Discos registrados</h3>

        {disks.length === 0 ? (
          <p>No hay discos registrados todavía.</p>
        ) : (
          <div className="disk-list">
            {disks.map((disk) => (
              <div
                key={disk.path}
                className={selectedDisk === disk.path ? 'disk-item selected' : 'disk-item'}
              >
                <div>
                  <strong>{disk.path}</strong>
                  <span>{disk.createdAt ? `Agregado: ${disk.createdAt}` : 'Disco local'}</span>
                </div>

                <button onClick={() => setSelectedDisk(disk.path)}>Seleccionar</button>
              </div>
            ))}
          </div>
        )}

        {error && <pre className="output error">{error}</pre>}
        {output && <pre className="output">{output}</pre>}
      </div>
    </section>
  );
}

export default DiskPage;