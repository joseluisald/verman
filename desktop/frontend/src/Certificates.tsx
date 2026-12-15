import { useState } from "react";
import { api, preview } from "./bridge";

export function Certificates() {
  const [host, setHost] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [saved, setSaved] = useState("");

  async function generate() {
    setBusy(true);
    setError("");
    setSaved("");
    try {
      const path = await api.GenerateLocalCertificate(host, password);
      if (path) {
        setSaved(path);
        setPassword("");
      }
    } catch (reason) {
      setError(String(reason));
    } finally {
      setBusy(false);
    }
  }

  return <div className="windows-setup">
    <section className="panel windows-panel certificate-panel">
      <div className="windows-panel-heading">
        <div>
          <h2>Gerar certificado local</h2>
          <p className="footnote">Crie um PFX com chave privada para importar no Windows ou no IIS depois.</p>
        </div>
      </div>
      <form className="certificate-panel" onSubmit={event => {
        event.preventDefault();
        if (!busy && !preview) void generate();
      }}>
        <div className="certificate-form">
          <label>Domínio de desenvolvimento
            <input value={host} required maxLength={254} disabled={busy} onChange={event => setHost(event.target.value)}
              placeholder="meuapp.test" autoCapitalize="off" spellCheck={false} />
          </label>
          <label>Senha do PFX
            <input type="password" value={password} required minLength={12} maxLength={128} autoComplete="new-password"
              disabled={busy} onChange={event => setPassword(event.target.value)} />
          </label>
        </div>
        <p className="footnote">Use pelo menos 12 caracteres e guarde a senha para importar o certificado.</p>
        {preview && <p className="footnote">A geração do arquivo está disponível no aplicativo Windows.</p>}
        <div className="certificate-actions">
          <button className="primary" disabled={preview || busy || !host.trim() || password.length < 12}>
            {busy ? "Aguardando…" : "Gerar e salvar PFX"}
          </button>
        </div>
        {error && <p className="banner error" role="alert">{error}</p>}
        {saved && <p className="footnote" role="status">Certificado salvo em <strong>{saved}</strong>.</p>}
      </form>
    </section>
  </div>;
}
