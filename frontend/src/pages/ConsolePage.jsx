import { useState } from 'react';
import { executeCommand } from '../api/miaApi.js';

function ConsolePage({ refreshGlobalData }) {
  const [command, setCommand] = useState('mount');
  const [input, setInput] = useState('');
  const [output, setOutput] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleExecute(event) {
    event.preventDefault();

    setOutput('');
    setError('');

    if (command.trim() === '') {
      setError('Debe escribir un comando.');
      return;
    }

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

  function loadExample(example) {
    setCommand(example);
    setInput('');
  }

  return (
    <section className="page">
      <div className="page-header">
        <h2>Consola de comandos</h2>
        <p>Ejecuta comandos del Proyecto 1 y Fase 2 desde la interfaz web.</p>
      </div>

      <div className="grid two-columns">
        <div className="card">
          <h3>Ejecutar comando</h3>

          <form onSubmit={handleExecute} className="form">
            <label>
              Comando
              <textarea
                rows="5"
                value={command}
                onChange={(event) => setCommand(event.target.value)}
                placeholder='mkdisk -size=20 -unit=M -path="./discos/test.dsk"'
              />
            </label>

            <label>
              Entrada para confirmaciones
              <textarea
                rows="3"
                value={input}
                onChange={(event) => setInput(event.target.value)}
                placeholder={'Ejemplo para confirmar: s\\n'}
              />
            </label>

            <button type="submit" disabled={loading}>
              {loading ? 'Ejecutando...' : 'Ejecutar'}
            </button>
          </form>
        </div>

        <div className="card">
          <h3>Ejemplos rápidos</h3>

          <div className="button-list">
            <button onClick={() => loadExample('mount')}>Ver montajes</button>
            <button onClick={() => loadExample('mkfs -type=full -id=551A')}>
              MKFS 551A
            </button>
            <button onClick={() => loadExample('login -user=root -pass=123 -id=551A')}>
              Login root
            </button>
            <button onClick={() => loadExample('mkdir -p -path=/home/user/docs')}>
              Crear carpeta
            </button>
            <button onClick={() => loadExample('mkfile -path=/home/user/docs/a.txt -size=20')}>
              Crear archivo
            </button>
          </div>

          {error && <pre className="output error">{error}</pre>}
          {output && <pre className="output">{output}</pre>}
        </div>
      </div>
    </section>
  );
}

export default ConsolePage;