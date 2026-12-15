import { useEffect, useState } from "react";
import { api } from "./bridge";
import type { CertificateInventory, CertificateRequest, Request } from "./types";

export const certificateActions: Record<CertificateRequest["action"], string> = {
  local: "Preparar certificado local",
  export: "Exportar PFX",
  untrust: "Remover confiança da autoridade local",
};

export function certificateConfirmation(request: CertificateRequest) {
  switch (request.action) {
    case "local": {
      const certificate = "O Verman vai gerar ou reaproveitar o certificado e confiar na autoridade de desenvolvimento neste computador.";
      return request.site_id
        ? "O domínio " + request.host + " apontará para 127.0.0.1 no arquivo hosts e usará HTTPS na porta 443 do site selecionado. " + certificate
        : certificate + " O certificado ficará disponível para exportar como PFX.";
    }
    case "export":
      return "Escolha onde salvar o PFX. A senha será solicitada na janela do Windows.";
    case "untrust":
      return "Este computador deixará de confiar nos certificados emitidos pela autoridade de desenvolvimento do Verman.";
  }
}

export function Certificates({ busy, confirm }: { busy: boolean; confirm: (request: Request) => void }) {
  const [inventory, setInventory] = useState<CertificateInventory>();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [host, setHost] = useState("");
  const [site, setSite] = useState("");

  useEffect(() => {
    let active = true;
    api.CertificateInventory().then(value => {
      if (active) {
        setInventory(value);
        if (value.sites?.length === 1) setSite(current => current || String(value.sites[0].id));
      }
    }).catch(reason => { if (active) setError(String(reason)); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, []);

  const sites = inventory?.sites ?? [];
  const certs = inventory?.certificates ?? [];
  const disabled = busy || loading;

  function ask(value: CertificateRequest) {
    confirm({ action: "certificate", certificate: value, language: "", version: "", global: false, allow_selected: false });
  }

  async function readInventory(elevated: boolean) {
    setLoading(true);
    setError("");
    try {
      const value = await (elevated ? api.CertificateInventoryElevated() : api.CertificateInventory());
      setInventory(value);
      setSite(current => {
        if (current === "0" || value.sites?.some(item => String(item.id) === current)) return current;
        return value.sites?.length === 1 ? String(value.sites[0].id) : "";
      });
    } catch (reason) { setError(String(reason)); }
    finally { setLoading(false); }
  }

  return <div className="windows-setup">
    {error && <p className="banner error" role="alert">{error}</p>}
    <section className="panel windows-panel certificate-panel">
      <div className="windows-panel-heading">
        <div>
          <h2>Configurar HTTPS local</h2>
          <p className="footnote">Informe o domínio de desenvolvimento e escolha o site do IIS.</p>
        </div>
      </div>
      <form className="certificate-panel" onSubmit={event => {
        event.preventDefault();
        if (!disabled && site && host.trim()) ask({ action: "local", host: host.trim().toLowerCase().replace(/\.$/, ""), site_id: Number(site) });
      }}>
        <div className="certificate-form">
          <label>Domínio de desenvolvimento
            <input value={host} required maxLength={254} onChange={event => setHost(event.target.value)}
              placeholder="meuapp.test" autoCapitalize="off" spellCheck={false} />
          </label>
          <label>Site do IIS
            <select required value={site} onChange={event => setSite(event.target.value)}>
              <option value="">Selecione um site</option>
              {sites.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
              <option value="0">Somente gerar certificado</option>
            </select>
          </label>
        </div>
        {inventory?.iis_status && <div className="certificate-actions">
          <button type="button" className="button small" disabled={disabled} onClick={() => void readInventory(true)}>Consultar sites com permissão administrativa</button>
          <p className="footnote">{inventory.iis_status}</p>
        </div>}
        <p className="windows-panel-note">{site === "0"
          ? "O Windows confiará na autoridade local. Depois, você poderá exportar o certificado como PFX."
          : "O Verman configura a confiança no Windows, aponta o domínio para 127.0.0.1 no arquivo hosts e conecta o certificado ao IIS na porta 443."}</p>
        <div className="certificate-actions">
          <button className="primary" disabled={disabled || !site || !host.trim()}>{site === "0" ? "Gerar certificado" : "Preparar HTTPS local"}</button>
        </div>
      </form>
    </section>
    <section className="panel windows-panel certificate-panel">
      <div className="windows-panel-heading">
        <h2>Certificados de desenvolvimento</h2>
        <button className="button small" disabled={disabled} onClick={() => void readInventory(false)}>Atualizar</button>
      </div>
      {loading ? <p className="footnote" role="status">Consultando o Windows…</p> :
        certs.length === 0 ? <p className="footnote">Os certificados emitidos pelo Verman aparecerão aqui.</p> :
          <ul className="local-certificates">
            {certs.map(cert => <li key={cert.thumbprint}>
              <div>
                <strong>{(cert.names ?? []).join(", ") || cert.thumbprint}</strong>
                <p className="footnote">Vence em {new Date(cert.expires).toLocaleDateString("pt-BR")}</p>
              </div>
              <button className="button small" disabled={busy} onClick={() => ask({ action: "export", thumbprint: cert.thumbprint })}>Exportar PFX</button>
            </li>)}
          </ul>}
      {inventory?.trust_installed && <details className="windows-legacy">
        <summary>Confiança no Windows</summary>
        <button className="button small" disabled={disabled} onClick={() => ask({ action: "untrust" })}>Remover confiança da autoridade local</button>
      </details>}
    </section>
  </div>;
}
