import { useState } from 'react';
import { generateReport, getStaticText, toStaticUrl } from '../api/miaApi.js';

const REPORTS = [
  { name: 'tree', label: 'Tree', type: 'image' },
  { name: 'inode', label: 'Inodos', type: 'image' },
  { name: 'block', label: 'Bloques', type: 'image' },
  { name: 'disk', label: 'Disk', type: 'image' },
  { name: 'mbr', label: 'MBR', type: 'image' },
  { name: 'sb', label: 'SuperBlock', type: 'image' },
  { name: 'bm_inode', label: 'Bitmap Inodos', type: 'text' },
  { name: 'bm_block', label: 'Bitmap Bloques', type: 'text' },
  { name: 'file', label: 'File', type: 'text', needsPath: true },
  { name: 'ls', label: 'LS', type: 'image', needsPath: true }
];

function ReportsPage({ selectedId }) {
  const [pathFileLS, setPathFileLS] = useState('/users.txt');
  const [selectedReport, setSelectedReport] = useState(null);
  const [reportText, setReportText] = useState('');
  const [error, setError] = useState('');
  const [loadingReport, setLoadingReport] = useState('');

  async function handleGenerate(report) {
    setError('');
    setSelectedReport(null);
    setReportText('');

    if (!selectedId) {
      setError('Debe seleccionar una partición montada.');
      return;
    }

    if (report.needsPath && pathFileLS.trim() === '') {
      setError(`El reporte ${report.label} necesita una ruta en path_file_ls.`);
      return;
    }

    try {
      setLoadingReport(report.name);

      const response = await generateReport(
        report.name,
        selectedId,
        report.needsPath ? pathFileLS : ''
      );

      const data = response.data;
      setSelectedReport(data);

      if (data.type === 'text') {
        const text = await getStaticText(data.url);
        setReportText(text);
      }
    } catch (err) {
      setError(err.message);
    } finally {
      setLoadingReport('');
    }
  }

  return (
    <section className="page">
      <div className="page-header">
        <h2>Reportes</h2>
        <p>Genera y visualiza reportes del sistema de archivos desde el backend.</p>
      </div>

      {!selectedId && (
        <div className="info-box warning">
          Selecciona una partición montada desde el panel izquierdo.
        </div>
      )}

      <div className="grid two-columns">
        <div className="card">
          <h3>Generar reporte</h3>

          <label className="form-label">
            Ruta para reportes File / LS
            <input
              value={pathFileLS}
              onChange={(event) => setPathFileLS(event.target.value)}
              placeholder="/users.txt"
            />
          </label>

          <div className="report-grid">
            {REPORTS.map((report) => (
              <button
                key={report.name}
                onClick={() => handleGenerate(report)}
                disabled={loadingReport !== '' || !selectedId}
              >
                {loadingReport === report.name ? 'Generando...' : report.label}
              </button>
            ))}
          </div>

          {error && <pre className="output error">{error}</pre>}
        </div>

        <div className="card">
          <h3>Resultado</h3>

          {!selectedReport && <p>No hay reporte seleccionado.</p>}

          {selectedReport && (
            <div className="report-info">
              <p>
                <strong>Nombre:</strong> {selectedReport.name}
              </p>
              <p>
                <strong>Tipo:</strong> {selectedReport.type}
              </p>
              <p>
                <strong>Archivo:</strong> {selectedReport.path}
              </p>
              <a
                href={toStaticUrl(selectedReport.url)}
                target="_blank"
                rel="noreferrer"
              >
                Abrir reporte en otra pestaña
              </a>
            </div>
          )}
        </div>
      </div>

      {selectedReport?.type === 'image' && (
        <div className="card">
          <h3>Vista previa</h3>
          <div className="image-report-wrapper">
            <img
              src={toStaticUrl(selectedReport.url)}
              alt={`Reporte ${selectedReport.name}`}
            />
          </div>
        </div>
      )}

      {selectedReport?.type === 'text' && (
        <div className="card">
          <h3>Contenido del reporte</h3>
          <pre className="file-content">{reportText}</pre>
        </div>
      )}
    </section>
  );
}

export default ReportsPage;