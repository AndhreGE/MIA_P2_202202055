import { useState } from 'react';
import { executeCommand } from '../api/miaApi.js';

function quote(value) {
  return `"${String(value).replaceAll('"', '')}"`;
}

function LoginPage({ session, mounts, selectedId, setSelectedId, refreshGlobalData }) {
  const [username, setUsername] = useState('root');
  const [password, setPassword] = useState('123');
  const [output, setOutput] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleLogin(event) {
    event.preventDefault();

    setOutput('');
    setError('');

    if (!selectedId) {
      setError('Debe seleccionar una partición montada.');
      return;
    }

    const command = `login -user=${quote(username)} -pass=${quote(password)} -id=${quote(selectedId)}`;

    try {
      setLoading(true);
      const response = await executeCommand(command);
      setOutput(response.output || response.message);
      await refreshGlobalData();
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  async function handleLogout() {
    setOutput('');
    setError('');

    try {
      setLoading(true);
      const response = await executeCommand('logout');
      setOutput(response.output || response.message);
      await refreshGlobalData();
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  return (
    <section className="page">
      <div className="page-header">
        <h2>Login</h2>
        <p>Inicia sesión en una partición montada para usar comandos protegidos.</p>
      </div>

      <div className="grid two-columns">
        <div className="card">
          <h3>Iniciar sesión</h3>

          <form onSubmit={handleLogin} className="form">
            <label>
              Partición montada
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
            </label>

            <label>
              Usuario
              <input
                value={username}
                onChange={(event) => setUsername(event.target.value)}
                placeholder="root"
              />
            </label>

            <label>
              Contraseña
              <input
                type="password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                placeholder="123"
              />
            </label>

            <button type="submit" disabled={loading}>
              {loading ? 'Procesando...' : 'Login'}
            </button>
          </form>

          {session?.active && (
            <button className="danger-button" onClick={handleLogout} disabled={loading}>
              Logout
            </button>
          )}
        </div>

        <div className="card">
          <h3>Estado actual</h3>

          {session?.active ? (
            <div className="info-box success">
              <p>
                <strong>Sesión activa:</strong> Sí
              </p>
              <p>
                <strong>Usuario:</strong> {session.username}
              </p>
              <p>
                <strong>Grupo:</strong> {session.group}
              </p>
              <p>
                <strong>Partición:</strong> {session.id}
              </p>
            </div>
          ) : (
            <div className="info-box">
              <p>No hay sesión activa.</p>
            </div>
          )}

          {error && <pre className="output error">{error}</pre>}
          {output && <pre className="output">{output}</pre>}
        </div>
      </div>
    </section>
  );
}

export default LoginPage;