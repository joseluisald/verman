import { useEffect, useState } from "react";
import { api } from "./bridge";
import type { Request, WindowsComponent } from "./types";

const iisPreset = ["iis", "rewrite", "arr", "php-manager", "vc-v14-x64"];

export function WindowsSetup({ busy, confirm }: { busy: boolean; confirm: (request: Request) => void }) {
  const [catalog, setCatalog] = useState<WindowsComponent[]>([]);
  const [selected, setSelected] = useState<string[]>([]);
  const [error, setError] = useState("");
  const [refresh, setRefresh] = useState(0);
  const [loading, setLoading] = useState(true);
  useEffect(() => {
    let active = true;
    setError("");
    setLoading(true);
    api.WindowsComponents().then(items => {
      if (active) {
        setCatalog(items);
        setSelected(current => current.filter(id => items.some(item => item.id === id && !item.installation.installed && !item.unavailable)));
      }
    }).catch(reason => {
      if (active) setError(String(reason));
    }).finally(() => {
      if (active) setLoading(false);
    });
    return () => { active = false; };
  }, [refresh]);

  const installed = new Set(catalog.filter(item => item.installation.installed).map(item => item.id));
  const pending = new Set(selected.filter(id => !installed.has(id)));
  const required = new Set<string>();
  if (pending.has("arr") && !installed.has("rewrite")) required.add("rewrite");
  if (!installed.has("iis") && ["arr", "rewrite", "php-manager", "php-manager-x86", "web-deploy", "aspnet-hosting"].some(id => pending.has(id))) {
    required.add("iis");
  }
  if (pending.has("sqlsrv") && !installed.has("odbc18")) required.add("odbc18");
  const components = catalog.filter(item => pending.has(item.id) || required.has(item.id)).map(item => item.id);
  const vcBundle = catalog.filter(item => item.group === "vc" && !item.id.startsWith("vc-2015-") && !item.installation.installed).map(item => item.id);
  const disabled = busy || loading || !!error;

  function toggle(id: string, checked: boolean) {
    const alternative = id === "php-manager" ? "php-manager-x86" : id === "php-manager-x86" ? "php-manager" :
      id.startsWith("vc-2015-") ? id.replace("vc-2015-", "vc-v14-") :
      id.startsWith("vc-v14-") ? id.replace("vc-v14-", "vc-2015-") : "";
    setSelected(current => checked ? [...current.filter(entry => entry !== alternative), id] : current.filter(entry => entry !== id));
  }

  function choices(items: WindowsComponent[]) {
    return <div className="windows-components">
      {items.map(item => {
        const status = item.installation;
        const included = required.has(item.id);
        const checked = status.installed || included || pending.has(item.id);
        const label = status.provided_by_v14 ? "Atendido pelo v14" : status.installed ? "Instalado" :
          status.version ? "Versão anterior detectada" : included ? "Dependência incluída" : "";
        return <label className={`windows-component${checked ? " is-checked" : ""}${status.installed ? " is-installed" : ""}`} key={item.id}>
          <input type="checkbox" checked={checked} disabled={disabled || status.installed || included || !!item.unavailable}
            onChange={event => toggle(item.id, event.target.checked)} />
          <span className="windows-component-body">
            <strong>{item.name}</strong>
            {item.detail && <span className="footnote">{item.detail}</span>}
            {item.php_version && <span className="footnote">PHP global {item.php_version}</span>}
            {item.unavailable && <span className="footnote">{item.unavailable}</span>}
            {status.path && <code className="footnote">{status.path}</code>}
            {label && <span className={`windows-component-status${status.installed ? " detected" : ""}`}>
              {label}{status.version && ` · ${status.version}`}
            </span>}
          </span>
        </label>;
      })}
    </div>;
  }

  return <div className="windows-setup">
    <div className="windows-inventory">
      <p role="status">{loading ? "Verificando os componentes do Windows…" :
        error ? "Não foi possível verificar os componentes." :
        `${installed.size} de ${catalog.length} opções já atendidas neste computador`}</p>
      <button className="button small" disabled={busy || loading} onClick={() => setRefresh(value => value + 1)}>Atualizar detecção</button>
    </div>
    {error && <p className="banner error" role="alert">{error}</p>}
    {catalog.length > 0 && <>
    <section className="panel windows-panel">
      <div className="windows-panel-heading">
        <div>
          <h2>Servidor IIS</h2>
          <p className="footnote">Recursos do Windows e extensões para hospedar aplicações.</p>
        </div>
        <button className="button small" disabled={disabled || iisPreset.every(id => installed.has(id))}
          onClick={() => setSelected(current => [...new Set([
            ...current.filter(id => id !== "vc-2015-x64" && id !== "php-manager-x86"),
            ...iisPreset.filter(id => !installed.has(id)),
          ])])}>Selecionar kit IIS e PHP</button>
      </div>
      {choices(catalog.filter(item => item.group === "iis"))}
      <p className="windows-panel-note">Para publicar um site PHP, registre o executável <code>php-cgi.exe</code> da versão escolhida no IIS.</p>
    </section>
    <section className="panel windows-panel">
      <div className="windows-panel-heading">
        <div>
          <h2>Visual C++ Redistributable</h2>
          <p className="footnote">Bibliotecas necessárias para executar aplicações compiladas com Visual C++.</p>
        </div>
        <button className="button small" disabled={disabled || !vcBundle.length}
          onClick={() => {
            setSelected(current => [...current.filter(id => !id.startsWith("vc-")), ...vcBundle]);
          }}>Selecionar pacote completo</button>
      </div>
      <div className="windows-current">
        <h3>Pacote atual para Visual Studio 2022 e 2026</h3>
        <p className="footnote">Use x64 para PHP do Verman. Escolha x86 para aplicações de 32 bits.</p>
        {choices(catalog.filter(item => item.group === "vc" && !item.legacy))}
      </div>
      <details className="windows-legacy" open={components.some(id => id.startsWith("vc-") && !id.startsWith("vc-v14-")) || undefined}>
        <summary>Versões legadas de 2005 a 2015</summary>
        <p className="footnote">Instale conforme a exigência da aplicação. O pacote completo inclui o v14 atual, que também atende a família de 2015.</p>
        {choices(catalog.filter(item => item.group === "vc" && item.legacy))}
      </details>
    </section>
    <section className="panel windows-panel">
      <div className="windows-panel-heading">
        <div>
          <h2>Hospedagem, publicação e banco de dados</h2>
          <p className="footnote">Escolha os extras conforme os sites e aplicações deste computador.</p>
        </div>
      </div>
      {choices(catalog.filter(item => item.group === "extras"))}
    </section>
    <footer className="windows-setup-actions">
      <p role="status">{components.length === 1 ? "1 componente para instalar" : `${components.length} componentes para instalar`}</p>
      <div>
        <button className="button" disabled={disabled || !components.length} onClick={() => setSelected([])}>Limpar seleção</button>
        <button className="primary" disabled={disabled || !components.length} onClick={() => {
          const version = components.includes("sqlsrv") ? catalog.find(item => item.id === "sqlsrv")?.php_version || "" : "";
          confirm({ action: "windows_setup", language: "", version, global: false, allow_selected: false, components });
        }}>Instalar selecionados</button>
      </div>
    </footer>
    </>}
  </div>;
}
