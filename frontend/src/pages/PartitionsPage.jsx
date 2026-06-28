import { useState } from 'react';
import { executeCommand, generateReport, toStaticUrl } from '../api/miaApi.js';

function quote(value) {
  return `"${String(value).replaceAll('"', '')}"`;
}

function PartitionsPage({
  selectedDisk,
  mounts,
  selectedId,
  setSelectedId,
  refreshGlobalData
}) {
  const [partitionName, setPartitionName] = useState('Part1');
  const [size, setSize] = useState('8');
  const [unit, setUnit] = useState('M');
  const [type, setType] = useState('P');
  const [fit, setFit] = useState('WF');
  const [deleteMode, setDeleteMode] = useState('fast');
  const [formatType, setFormatType] = useState('full');
  const [output, setOutput] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const [report, setReport] = useState(null);
  const [reportError, setReportError] = useState('');
  const [loadingReport, setLoadingReport] = useState('');

  async function runCommand(command, input = '') {
    setOutput('');
    setError('');

    try {
      setLoading(true);
      const response = await executeCommand(command, input);
      setOutput(response.output || response.message);
      await refreshGlobalData();
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  async function handleCreatePartition(event) {
    event.preventDefault();

    if (!selectedDisk) {
      setError('Debe seleccionar un disco primero.');
      return;
    }

    if (!partitionName.trim()) {
      setError('El nombre de la partición es obligatorio.');
      return;
    }

    if (!size || Number(size) <= 0) {
      setError('El tamaño de la partición debe ser mayor a 0.');
      return;
    }

    const command =
      `fdisk -size=${size} -unit=${unit} -type=${type} -fit=${fit} ` +
      `-path=${quote(selectedDisk)} -name=${quote(partitionName)}`;

    await runCommand(command);
  }

  async function handleDeletePartition() {
    if (!selectedDisk) {
      setError('Debe seleccionar un disco primero.');
      return;
    }

    if (!partitionName.trim()) {
      setError('Debe indicar el nombre de la partición.');
      return;
    }

    const ok = window.confirm(
      `¿Seguro que deseas eliminar la partición ${partitionName} del disco ${selectedDisk}?`
    );

    if (!ok) {
      return;
    }

    const command =
      `fdisk -delete=${deleteMode} -path=${quote(selectedDisk)} ` +
      `-name=${quote(partitionName)}`;

    await runCommand(command, 's\n');
  }

  async function handleMountPartition() {
    if (!selectedDisk) {
      setError('Debe seleccionar un disco primero.');
      return;
    }

    if (!partitionName.trim()) {
      setError('Debe indicar el nombre de la partición.');
      return;
    }

    const command = `mount -path=${quote(selectedDisk)} -name=${quote(partitionName)}`;

    await runCommand(command);
  }

  async function handleUnmountPartition() {
    if (!selectedId) {
      setError('Debe seleccionar una partición montada.');
      return;
    }

    const command = `unmount -id=${quote(selectedId)}`;

    await runCommand(command);
    setSelectedId('');
  }

  async function handleFormatPartition() {
    if (!selectedId) {
      setError('Debe seleccionar una partición montada.');
      return;
    }

    const ok = window.confirm(
      `¿Seguro que deseas formatear la partición ${selectedId}? Se perderá su contenido.`
    );

    if (!ok) {
      return;
    }

    const command = `mkfs -type=${formatType} -id=${quote(selectedId)}`;

    await runCommand(command);
  }

  async function handleGenerateReport(name) {
    setReport(null);
    setReportError('');

    if (!selectedId) {
      setReportError('Debe seleccionar una partición montada para generar reportes.');
      return;
    }

    try {
      setLoadingReport(name);
      const response = await generateReport(name, selectedId);
      setReport(response.data);
    } catch (err) {
      setReportError(err.message);
    } finally {
      setLoadingReport('');
    }
  }

  return (
    <section className="page">
      <div className="page-header">
        <h2>Particiones</h2>
        <p>Crea, elimina, monta, desmonta, formatea y genera reportes de particiones.</p>
      </div>

      {!selectedDisk && (
        <div className="info-box warning">
          Primero selecciona o crea un disco en la sección Discos.
        </div>
      )}

      <div className="card">
        <h3>Disco seleccionado</h3>
        <p className="selected-path">{selectedDisk || 'Ningún disco seleccionado'}</p>
      </div>

      <div className="grid two-columns">
        <div className="card">
          <h3>Crear partición</h3>

          <form className="form" onSubmit={handleCreatePartition}>
            <label>
              Nombre
              <input
                value={partitionName}
                onChange={(event) => setPartitionName(event.target.value)}
                placeholder="Part1"
              />
            </label>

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
              Tipo
              <select value={type} onChange={(event) => setType(event.target.value)}>
                <option value="P">Primaria</option>
                <option value="E">Extendida</option>
                <option value="L">Lógica</option>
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

            <button type="submit" disabled={loading || !selectedDisk}>
              Crear partición
            </button>
          </form>
        </div>

        <div className="card">
          <h3>Acciones sobre partición</h3>

          <div className="action-panel">
            <label className="form-label">
              Nombre de partición
              <input
                value={partitionName}
                onChange={(event) => setPartitionName(event.target.value)}
                placeholder="Part1"
              />
            </label>

            <button disabled={loading || !selectedDisk} onClick={handleMountPartition}>
              Montar partición
            </button>

            <div className="inline-controls">
              <select
                value={deleteMode}
                onChange={(event) => setDeleteMode(event.target.value)}
              >
                <option value="fast">Delete Fast</option>
                <option value="full">Delete Full</option>
              </select>

              <button
                className="danger-button no-margin"
                disabled={loading || !selectedDisk}
                onClick={handleDeletePartition}
              >
                Eliminar partición
              </button>
            </div>

            <div className="inline-controls">
              <select
                value={formatType}
                onChange={(event) => setFormatType(event.target.value)}
              >
                <option value="full">Formato Full</option>
                <option value="fast">Formato Fast</option>
              </select>

              <button disabled={loading || !selectedId} onClick={handleFormatPartition}>
                Formatear seleccionada
              </button>
            </div>

            <button
              className="danger-button no-margin"
              disabled={loading || !selectedId}
              onClick={handleUnmountPartition}
            >
              Desmontar seleccionada
            </button>
          </div>
        </div>
      </div>

      <div className="card">
        <h3>Particiones montadas</h3>

        {mounts.length === 0 ? (
          <p>No hay particiones montadas.</p>
        ) : (
          <div className="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th>ID</th>
                  <th>Nombre</th>
                  <th>Disco</th>
                  <th>Tipo</th>
                  <th>Fit</th>
                  <th>Inicio</th>
                  <th>Tamaño</th>
                  <th>Acción</th>
                </tr>
              </thead>

              <tbody>
                {mounts.map((mount) => (
                  <tr key={mount.id} className={selectedId === mount.id ? 'selected-row' : ''}>
                    <td>{mount.id}</td>
                    <td>{mount.name}</td>
                    <td>{mount.path}</td>
                    <td>{mount.type}</td>
                    <td>{mount.fit}</td>
                    <td>{mount.start}</td>
                    <td>{mount.size}</td>
                    <td>
                      <button onClick={() => setSelectedId(mount.id)}>Seleccionar</button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        {error && <pre className="output error">{error}</pre>}
        {output && <pre className="output">{output}</pre>}
      </div>

      <div className="grid two-columns">
        <div className="card">
          <h3>Reportes de disco / partición</h3>

          <p>
            Partición seleccionada:{' '}
            <strong>{selectedId || 'Ninguna partición montada seleccionada'}</strong>
          </p>

          <div className="report-grid">
            <button
              disabled={!selectedId || loadingReport !== ''}
              onClick={() => handleGenerateReport('disk')}
            >
              {loadingReport === 'disk' ? 'Generando...' : 'Disk'}
            </button>

            <button
              disabled={!selectedId || loadingReport !== ''}
              onClick={() => handleGenerateReport('mbr')}
            >
              {loadingReport === 'mbr' ? 'Generando...' : 'MBR'}
            </button>

            <button
              disabled={!selectedId || loadingReport !== ''}
              onClick={() => handleGenerateReport('sb')}
            >
              {loadingReport === 'sb' ? 'Generando...' : 'SuperBlock'}
            </button>

            <button
              disabled={!selectedId || loadingReport !== ''}
              onClick={() => handleGenerateReport('tree')}
            >
              {loadingReport === 'tree' ? 'Generando...' : 'Tree'}
            </button>
          </div>

          {reportError && <pre className="output error">{reportError}</pre>}
        </div>

        <div className="card">
          <h3>Reporte generado</h3>

          {!report && <p>No hay reporte generado todavía.</p>}

          {report && (
            <div className="report-info">
              <p>
                <strong>Nombre:</strong> {report.name}
              </p>
              <p>
                <strong>Tipo:</strong> {report.type}
              </p>
              <p>
                <strong>Ruta:</strong> {report.path}
              </p>

              <a href={toStaticUrl(report.url)} target="_blank" rel="noreferrer">
                Abrir reporte en otra pestaña
              </a>
            </div>
          )}
        </div>
      </div>

      {report?.type === 'image' && (
        <div className="card">
          <h3>Vista previa del reporte</h3>

          <div className="image-report-wrapper">
            <img src={toStaticUrl(report.url)} alt={`Reporte ${report.name}`} />
          </div>
        </div>
      )}
    </section>
  );
}

export default PartitionsPage;