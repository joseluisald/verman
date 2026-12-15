import { languages, names, descriptions } from "./tools";
import type { Bridge, Snapshot, Operation, Language, Request, ExternalExecutable } from "./types";
export const preview = !window.go?.main?.App;
const installed: Record<Language, string[]> = {
  node: ["22.12.0", "22.11.0"],
  php: ["8.5.12"],
  python: ["3.14.10"], bun: [], go: [], dotnet: [], deno: [], git: [], rust: [], composer: [], yarn: [], pnpm: [], vcpkg: [], chocolatey: [],
};
const global: Partial<Record<Language, string>> = {
  node: "22.11.0",
  php: "8.5.12",
  python: "3.14.10",
};
const previous: Partial<Record<Language, string>> = {};
function select(language: Language, version: string) {
  if (global[language] && global[language] !== version) previous[language] = global[language];
  global[language] = version;
}
const operations: Operation[] = [];
const installedWindows = new Set(["iis", "vc-2010-x86", "vc-v14-x64"]);
let demoTrust = false;
const demoCertificates: Awaited<ReturnType<Bridge["CertificateInventory"]>>["certificates"] = [];
const demoExternalPHP: ExternalExecutable = { path: "D:\\PHP\\php-8.3.7\\php.exe", source: "path" };
const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));
const demo: Bridge = {
  async Snapshot() {
    return {
      tools: (Object.keys(installed) as Language[]).map((language) => ({
        language,
        installed: [...installed[language]],
        global_version: global[language] || "",
        previous: installed[language].includes(previous[language] || "") ? previous[language] : undefined,
      })),
      diagnosis: {
        issues: true,
        warnings: [],
        tools: (Object.keys(installed) as Language[]).map((language) => ({
          language,
          version: global[language],
          source: global[language] ? "global" : "none",
          installed: installed[language].includes(global[language] || ""),
          path_matches: language !== "php",
          uses_shim: language !== "php",
          status: language === "php" ? "activation_required" : "shim_ready",
          path_executable:
            language === "php"
              ? demoExternalPHP.path
              : "C:\\verman\\bin\\" + language + ".exe",
          external_executables: language === "php"
            ? [demoExternalPHP]
            : undefined,
          expected_executable:
            "C:\\Users\\voce\\.verman\\installs\\" +
            language +
            "\\" +
            (global[language]) +
            "\\" +
            language +
            ".exe",
          detail:
            language === "php"
              ? "Há um PHP externo antes dos shims. Configure o PATH e reabra o terminal uma vez."
              : "",
        })),
      },
    } as Snapshot;
  },
  async Updates() {
    return languages.filter(language => global[language]).map(language => {
      const current = global[language]!;
      const latest = language === "node" ? "24.0.0" : current;
      const lts = language === "node" ? "22.12.0" : undefined;
      return { language, current, installed: [...installed[language]], latest, lts,
        previous: installed[language].includes(previous[language] || "") ? previous[language] : undefined,
        latest_update: language === "node" && current !== latest,
        lts_update: current === "22.11.0" };
    });
  },
  async Which(command) {
    const owner = command === "npm" || command === "npx" ? "node" : languages.find(language => language === command);
    if (!owner) return { command, uses_shim: false, status: "not_found", detail: "Comando ausente na prévia." };
    return {
      command, owner, global_version: global[owner],
      path_executable: owner === "php" ? demoExternalPHP.path : `C:\\verman\\bin\\${command}.exe`,
      external_executables: owner === "php" ? [demoExternalPHP] : undefined,
      executable: `C:\\verman\\tools\\${owner}\\${global[owner]}\\${owner}.exe`,
      uses_shim: owner !== "php", status: owner === "php" ? "activation_required" : "shim_ready",
    };
  },
  async ExportEnvironment() {
    const url = URL.createObjectURL(new Blob([JSON.stringify({ schema: 1, tools: global }, null, 2)], { type: "application/json" }));
    const link = document.createElement("a");
    link.href = url;
    link.download = "verman-environment.json";
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
    return true;
  },
  async PreviewImport() {
    const version = "22.12.0";
    const current = global.node || "";
    return {
      manifest: { schema: 1, tools: { node: version } },
      expected: { node: current },
      entries: [{ language: "node", current, version, installed: installed.node.includes(version) }],
    };
  },
  async Catalog(language, history) {
    await wait(220);
    const samples: Record<Language, string[]> = {
      node: ["24.0.0", "22.12.0", "22.11.0"],
      php: ["8.5.12", "8.4.27", "8.3.1"],
      python: ["3.15.2", "3.14.10", "3.15.1"], bun: ["1.4.4"], go: ["1.27.4"], dotnet: ["10.0.404", "8.0.428"], deno: ["2.9.8"], git: ["2.56.1"], rust: ["1.92.0"], composer: ["2.11.2"], yarn: ["4.18.1"], pnpm: ["12.21.0"], vcpkg: ["2026.10.29"], chocolatey: ["2.7.5"],
    };
    return {
      language,
      versions: samples[language]
        .filter((_, i) => history || i < 2)
        .map((version) => ({
          version,
          build: version,
          variant: language === "php" ? "nts-vs17-x64" : "",
          installed: installed[language].includes(version),
          policy: {
            provider:
              language === "python"
                ? "Astral python-build-standalone"
                : "Distribuição oficial",
            trust: "publisher_sha256_https",
            installable: version !== "8.3.1",
            unavailable_reason:
              version === "8.3.1" ? "SHA-256 oficial ausente" : undefined,
            support: "supported_branch",
            policy_source: "",
            policy_reviewed: "2026-11-18",
          },
        })),
      fetched_at: new Date().toISOString(),
      warning: "",
      from_cache: false,
      stale: false,
    };
  },
  async Start(request: Request) {
    if (operations.some((o) => o.status === "running"))
      throw Error("Aguarde ou cancele a operação atual.");
    const op: Operation = {
      id: crypto.randomUUID(),
      request,
      status: "running",
      phase: "downloading",
      bytes: 0,
      total: 30 * 1024 * 1024,
      message: "",
      started: new Date().toISOString(),
    };
    operations.unshift(op);
    const timer = setInterval(() => {
      if (op.status !== "running") {
        clearInterval(timer);
        return;
      }
      op.bytes = Math.min(op.bytes + 5 * 1024 * 1024, op.total);
      if (op.bytes === op.total) {
        op.status = "succeeded";
        op.finished = new Date().toISOString();
        if (request.action === "certificate" && request.certificate) {
          const certificate = request.certificate;
          if (certificate.action === "local" && certificate.host) {
            demoTrust = true;
            const host = certificate.host.toLowerCase();
            if (!demoCertificates.some(item => item.names.includes(host))) {
              demoCertificates.push({
                names: [host],
                thumbprint: Array.from(crypto.getRandomValues(new Uint8Array(20)), byte => byte.toString(16).padStart(2, "0")).join(""),
                expires: new Date(Date.now() + 365 * 86400000).toISOString(),
              });
            }
          }
          if (certificate.action === "untrust") demoTrust = false;
        } else if (request.action === "windows_setup") {
          for (const component of request.components || []) installedWindows.add(component);
        } else if (request.action === "import") {
          for (const entry of request.plan?.entries || []) {
            if (!installed[entry.language].includes(entry.version)) installed[entry.language].push(entry.version);
            select(entry.language, entry.version);
          }
        } else if (request.language && request.action === "uninstall")
          installed[request.language] = installed[request.language].filter(
            (v) => v !== request.version,
          );
        else if (request.language && ["install", "select", "update", "rollback"].includes(request.action)) {
          if (!installed[request.language].includes(request.version))
            installed[request.language].push(request.version);
          if (request.global)
            select(request.language, request.version);
        }
        clearInterval(timer);
      }
    }, 300);
    return op.id;
  },
  async Operations() {
    return structuredClone(operations);
  },
  async Cancel(id) {
    const op = operations.find((o) => o.id === id);
    if (op) {
      op.status = "canceled";
      op.finished = new Date().toISOString();
    }
  },
  async SetupInfo() {
    return {
      version: "0.6.4 · prévia",
      cli_path: "C:\\verman\\verman.exe",
      cli_exists: true,
      shims: Object.fromEntries(languages.map(language => [language, language !== "php"])) as Record<Language, boolean>,
      message: "Reabra terminais e editor depois de configurar o PATH.",
    };
  },
  async WindowsComponents() {
    const items = [
      { id: "iis", name: "IIS com FastCGI", group: "iis", detail: "Servidor web e console de gerenciamento", legacy: false },
      { id: "rewrite", name: "URL Rewrite 2.1", group: "iis", detail: "rewrite_amd64_en-US.msi", legacy: false },
      { id: "arr", name: "Application Request Routing 3.0", group: "iis", detail: "requestRouter_amd64.msi · requer URL Rewrite", legacy: false },
      { id: "php-manager", name: "PHP Manager for IIS 2.12", group: "iis", detail: "PHPManagerForIIS_x64.msi · projeto arquivado", legacy: true },
      { id: "web-deploy", name: "Web Deploy 4.0", group: "extras", detail: "Publicação e migração de sites IIS", legacy: false },
      { id: "win-acme", name: "win-acme", group: "extras", detail: "Cliente ACME portátil para certificados HTTPS", legacy: false },
      { id: "aspnet-hosting", name: "ASP.NET Core Hosting Bundle", group: "extras", detail: ".NET 10 LTS e integração com o IIS", legacy: false },
      { id: "odbc18", name: "Microsoft ODBC Driver 18", group: "extras", detail: "Drivers x64 e x86 para SQL Server e Azure SQL", legacy: false },
      { id: "sqlsrv", name: "SQLSRV e PDO_SQLSRV", group: "extras", detail: "Extensões para o PHP NTS x64 selecionado no Verman", legacy: false },
      ...["2005", "2008", "2010", "2012", "2013", "2015", "v14"].flatMap(version => ["x86", "x64"].map(arch => ({
        id: `vc-${version}-${arch}`, name: `Visual C++ ${version === "v14" ? "v14 atual" : version} (${arch})`,
        group: "vc" as const, detail: version === "v14" ? "Visual Studio 2017, 2019, 2022 e 2026" : "", legacy: version !== "v14",
      }))),
    ] as const;
    return items.map(item => {
      const covered = item.id.startsWith("vc-2015-") && installedWindows.has(item.id.replace("vc-2015-", "vc-v14-"));
      return {
        ...item,
        php_version: item.id === "sqlsrv" ? global.php : undefined,
        unavailable: item.id === "sqlsrv" && !global.php ? "Selecione uma versão global do PHP em Ferramentas." : undefined,
        installation: {
          installed: covered || installedWindows.has(item.id),
          version: covered || item.id === "vc-v14-x64" ? "14.52.37025.00" : undefined,
          provided_by_v14: covered,
        },
      };
    });
  },
  async CertificateInventory() {
    return {
      trust_installed: demoTrust,
      certificates: demoCertificates,
      sites: [{ id: 1, name: "Site de demonstração" }],
    };
  },
  async OpenLocalHTTPS() {
    throw Error("O site local pode ser aberto pelo aplicativo Windows.");
  },
  async CertificateInventoryElevated() {
    return demo.CertificateInventory();
  },
  async Documentation(topic) {
    if (topic === "FERRAMENTAS") return "# Ferramentas disponíveis\n\nPrévia com dados simulados. O aplicativo Windows usa os serviços reais.\n\n" + languages.map(language => `- **${names[language]}**: ${descriptions[language]}`).join("\n") + "\n\n```powershell\nverman list bun --available\nverman install bun latest --global\nbun --version\n```";
    return "# Primeiros passos\n\nEsta é uma prévia interativa, com dados de demonstração. O aplicativo Windows usa o estado real da sua máquina.\n\n## 1. Configure o PATH\n\nNo instalador, marque a configuração do PATH. Reabra os terminais e o editor uma vez.\n\n## 2. Instale as ferramentas\n\nMarque a opção global para usar a versão em qualquer pasta da sua conta Windows.\n\n```powershell\nverman install php latest --global\nphp -v\nverman doctor php\n```\n\n## 3. Abra um terminal\n\nO botão Abrir terminal prepara o ambiente do processo novo. Outros terminais já abertos não são alterados.";
  },
  async OpenTerminal() {
    throw Error(
      "A abertura de terminal está disponível no aplicativo Windows. A prévia não executa comandos na sua máquina.",
    );
  },
};
export const api: Bridge = window.go?.main?.App || demo;
