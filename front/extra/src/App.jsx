import { useState } from 'react';
import './App.css';

const codigoEjemplo = `private class inter {
    int x = 5;
    int a = 20;
    int b = 30;
    int c = 10;
    int d = 5;
    x = a + b / c * d;
}`;

function App() {
  const [codigo, setCodigo] = useState(codigoEjemplo);
  const [resultado, setResultado] = useState(null);
  const [cargando, setCargando] = useState(false);
  const [error, setError] = useState('');

  const handleAnalizar = async () => {
    setCargando(true);
    setError('');
    setResultado(null);

    try {
      const response = await fetch('http://localhost:8080/analizar', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ codigo: codigo }),
      });
      if (!response.ok) throw new Error(`Error del servidor: ${response.statusText}`);
      const data = await response.json();
      setResultado(data);
    } catch (err) {
      setError(`No se pudo conectar con el backend. ¿Está encendido? Error: ${err.message}`);
    } finally {
      setCargando(false);
    }
  };

  return (
    <div className="app-container">
      <header className="app-header">
        <h1>Analizador Go + React</h1>
        <p>Una interfaz moderna para el análisis de código.</p>
      </header>
      <main className="main-content">
        {/* Columna Izquierda: Editor de Código */}
        <div className="panel editor-panel">
          <h2>Código Fuente</h2>
          <textarea
            value={codigo}
            onChange={(e) => setCodigo(e.target.value)}
          />
          <button onClick={handleAnalizar} disabled={cargando}>
            {cargando ? 'Analizando...' : '🚀 Analizar Código'}
          </button>
        </div>

        {/* Columna Derecha: Resultados en Cards */}
        <div className="panel results-panel">
          {error && <div className="error-message">{error}</div>}
          {cargando && <div className="loading-message">Procesando...</div>}
          
          {resultado && !error && (
            <>
              {/* Card para Análisis Léxico */}
              <div className="result-card">
                <h3>Análisis Léxico</h3>
                <div className="card-content">
                  <table>
                    <thead><tr><th>Lexema</th><th>Componente (Token)</th></tr></thead>
                    <tbody>
                      {resultado.lexico.map((token, i) => <tr key={i}><td>{token.lexema}</td><td>{token.tipo}</td></tr>)}
                    </tbody>
                  </table>
                </div>
              </div>

              {/* Card para Análisis Sintáctico */}
              <div className="result-card">
                <h3>Análisis Sintáctico y Semántico</h3>
                <div className="card-content">
                   <pre className="sintax-result">{resultado.sintacticoSemantico}</pre>
                </div>
              </div>

              {/* Card para Código Intermedio */}
              <div className="result-card">
                <h3>Código Intermedio</h3>
                <div className="card-content">
                  <table>
                    <thead><tr><th>Operador</th><th>Arg 1</th><th>Arg 2</th><th>Resultado</th></tr></thead>
                    <tbody>
                      {resultado.intermedio.map((paso, i) => <tr key={i}><td>{paso.operador}</td><td>{paso.arg1}</td><td>{paso.arg2}</td><td>{paso.resultado}</td></tr>)}
                    </tbody>
                  </table>
                </div>
              </div>

              {/* Card para Resultado Final */}
              <div className="result-card final-card">
                <h3>✅ Resultado Final</h3>
                <div className="card-content">
                  <p className="final-result-text">{resultado.resultadoFinal}</p>
                </div>
              </div>
            </>
          )}

          {!resultado && !cargando && !error && (
             <div className="placeholder">Presiona "Analizar" para ver los resultados aquí.</div>
          )}
        </div>
      </main>
    </div>
  );
}

export default App;