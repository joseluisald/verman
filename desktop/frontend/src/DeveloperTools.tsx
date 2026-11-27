import { useEffect, useState } from "react";
import { api } from "./bridge";
import { names } from "./tools";
import type { CommandResolution, ExternalExecutable, ImportPlan, Request, Runtime, UpdateStatus } from "./types";

const message = (error: unknown) => error instanceof Error ? error.message : String(error);

type UpdatesProps = {
  tools: Runtime[];
  busy: boolean;
  confirm: (request: Request) => void;
  start: (request: Request) => Promise<void>;
};

export function DeveloperTools({ tools, busy, confirm, start }: UpdatesProps) {
  const [rows, setRows] = useState<UpdateStatus[]>([]);
  const [offline, setOffline] = useState(false);
  const [revision, setRevision] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [fileError, setFileError] = useState("");
  const [fileBusy, setFileBusy] = useState(false);
  const [exported, setExported] = useState(false);
  const [plan, setPlan] = useState<ImportPlan>();

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError("");
    setRows([]);
    api.Updates(offline)
      .then(value => { if (active) setRows(value); })
      .catch(error => { if (active) setError(message(error)); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [offline, revision]);

  async function transfer(action: "import" | "export") {
    setFileBusy(true);
    setFileError("");
    setExported(false);
    try {
      if (action === "export") setExported(await api.ExportEnvironment());
      else {
        const selected = await api.PreviewImport();
        if (selected) setPlan(selected);
      }
    } catch (error) {
      setFileError(message(error));
    } finally {
      setFileBusy(false);
    }
  }

  const globals = rows.length !== 0
    ? rows.map(row => ({ language: row.language, global_version: row.current, installed: row.installed, previous: row.previous }))
    : tools.filter(tool => tool.global_version);
  return (
    <div className="developer-tools">
      <section className="panel">
        <div className="panel-title">
          <h2>Versões globais</h2>
          <div className="developer-actions">
            <label className="check-label">
              <input type="checkbox" checked={offline} onChange={event => setOffline(event.target.checked)} />
              Offline
            </label>
            <button className="button small" disabled={loading} onClick={() => setRevision(value => value + 1)}>Consultar versões</button>
          </div>
        </div>
        {loading && <p className="developer-feedback" role="status">Consultando catálogos…</p>}
        {error && <p className="developer-feedback operation-error" role="alert">{error}</p>}
        {!loading && !error && rows.length === 0 && globals.length === 0 && (
          <p className="developer-feedback">Defina uma versão global em Ferramentas para acompanhar atualizações.</p>
        )}
        {(rows.length !== 0 || globals.length !== 0) && (
          <div className="table-wrap">
            <table className="versions-table">
              <thead><tr><th>Ferramenta</th><th>Global</th><th>Instaladas</th><th>Disponíveis</th><th>Ações</th></tr></thead>
              <tbody>
                {globals.map(tool => {
                  const row = rows.find(item => item.language === tool.language);
                  const update = (target: string) => confirm({ action: "update", language: tool.language, version: target, expected: row?.current, offline, global: true, allow_selected: false });
                  return (
                    <tr key={tool.language}>
                      <td><strong>{names[tool.language]}</strong>{row?.warning && <small>{row.warning}</small>}{row?.error && <small className="operation-error">{row.error}</small>}</td>
                      <td className="mono">{row?.current || tool.global_version}</td>
                      <td className="mono">{(row?.installed || tool.installed).join(", ") || "—"}</td>
                      <td>
                        <strong className="mono">{row?.latest || "—"}</strong>
                        {row?.lts && <small className="mono">LTS {row.lts}</small>}
                      </td>
                      <td>
                        <div className="developer-actions">
                          {row?.latest && row.latest_update && (
                            <button className="primary small" disabled={busy || (offline && !row.installed.includes(row.latest))} onClick={() => update(row.latest!)}>Atualizar para {row.latest}</button>
                          )}
                          {row?.lts && row.lts_update && row.lts !== row.latest && (
                            <button className="button small" disabled={busy || (offline && !row.installed.includes(row.lts))} onClick={() => update(row.lts!)}>Atualizar para LTS {row.lts}</button>
                          )}
                          {tool.previous && (
                            <button className="button small" disabled={busy} onClick={() => confirm({ action: "rollback", language: tool.language, version: tool.previous!, global: true, allow_selected: false })}>Voltar à versão anterior</button>
                          )}
                          {row?.latest && !row.latest_update && !tool.previous && <span className="badge ready">Em dia</span>}
                        </div>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </section>
      <section className="panel">
        <div className="panel-title">
          <h2>Transferir ambiente</h2>
          <div className="developer-actions">
            <button className="button small" disabled={busy || fileBusy} onClick={() => void transfer("export")}>Exportar JSON</button>
            <button className="button small" disabled={busy || fileBusy} onClick={() => void transfer("import")}>Abrir arquivo JSON</button>
          </div>
        </div>
        <p className="developer-feedback">Leve as versões globais exatas para outra conta ou computador.</p>
        {exported && <p className="developer-feedback" role="status">Arquivo exportado.</p>}
        {fileError && <p className="developer-feedback operation-error" role="alert">{fileError}</p>}
        {plan && (
          <div className="import-preview">
            <h3>Prévia da importação</h3>
            {plan.entries.length === 0 ? <p>O arquivo não define versões globais.</p> : (
              <ul>
                {plan.entries.map(entry => (
                  <li key={entry.language}>
                    <strong>{names[entry.language]}</strong> <span className="mono">{entry.current || "—"} → {entry.version}</span>
                    <small>{entry.problem || (entry.installed ? (entry.current === entry.version ? "Manter versão global" : "Usar instalação existente") : "Baixar e definir como global")}</small>
                  </li>
                ))}
              </ul>
            )}
            <div className="developer-actions">
              <button className="button small" onClick={() => setPlan(undefined)}>Fechar prévia</button>
              <button className="primary small" disabled={busy || fileBusy || !plan.entries.length || plan.entries.some(entry => !!entry.problem)}
                onClick={() => void start({ action: "import", language: "", version: "", global: true, allow_selected: false, plan })}>Importar versões</button>
            </div>
          </div>
        )}
      </section>
    </div>
  );
}

export function ExternalExecutableList({ entries }: { entries: ExternalExecutable[] }) {
  return (
    <ul className="external-executables">
      {entries.map(entry => (
        <li key={entry.path}>
          <code>{entry.path}</code>
          <span>{entry.source === "path" ? "No PATH" : "Local conhecido"}</span>
        </li>
      ))}
    </ul>
  );
}

export function CommandLookup() {
  const [command, setCommand] = useState("npm");
  const [result, setResult] = useState<CommandResolution>();
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function lookup() {
    setLoading(true);
    setError("");
    setResult(undefined);
    try { setResult(await api.Which(command.trim())); }
    catch (error) { setError(message(error)); }
    finally { setLoading(false); }
  }

  return (
    <section className="panel diagnosis command-lookup">
      <h2>Resolução de comando</h2>
      <form className="developer-actions" onSubmit={event => { event.preventDefault(); void lookup(); }}>
        <label className="search">
          <input aria-label="Nome do comando" placeholder="npm, php, cargo…" value={command} onChange={event => { setCommand(event.target.value); setResult(undefined); }} disabled={loading} />
        </label>
        <button className="button" type="submit" disabled={loading || !command.trim()}>{loading ? "Consultando…" : "Localizar comando"}</button>
      </form>
      {error && <p className="operation-error" role="alert">{error}</p>}
      {result && (
        <div role="status">
          <dl>
            <div><dt>Encontrado no PATH do app</dt><dd>{result.path_executable || "Não encontrado"}</dd></div>
            {!!result.external_executables?.length && <div><dt>Executáveis externos</dt><dd><ExternalExecutableList entries={result.external_executables} /></dd></div>}
            <div><dt>Executável usado pelo Verman</dt><dd>{result.executable || "—"}</dd></div>
            {result.global_version && <div><dt>Versão global</dt><dd>{result.owner && names[result.owner]} {result.global_version}</dd></div>}
            {!!result.arguments?.length && <div><dt>Argumentos do Verman</dt><dd>{result.arguments.join(" · ")}</dd></div>}
          </dl>
          {result.detail && <p>{result.detail}</p>}
        </div>
      )}
    </section>
  );
}
