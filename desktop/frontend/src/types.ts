export type Language = "node" | "php" | "python" | "bun" | "go" | "dotnet" | "deno" | "git" | "rust" | "composer" | "yarn" | "pnpm" | "vcpkg" | "chocolatey";
export type Runtime = {
  language: Language;
  installed: string[];
  global_version: string;
  previous?: string;
};
export type ExternalExecutable = {
  path: string;
  source: "path" | "known_location";
};
export type Diagnosis = {
  language: Language;
  version?: string;
  source: string;
  config_path?: string;
  installed: boolean;
  expected_executable?: string;
  path_executable?: string;
  external_executables?: ExternalExecutable[];
  path_matches: boolean;
  uses_shim?: boolean;
  status: string;
  detail?: string;
};
export type Snapshot = {
  tools: Runtime[];
  diagnosis: {
    issues: boolean;
    tools: Diagnosis[];
    warnings: string[];
    virtual_environment?: string;
  };
};
export type Release = {
  version: string;
  build: string;
  variant: string;
  installed: boolean;
  policy: {
    provider: string;
    trust: string;
    installable: boolean;
    unavailable_reason?: string;
    support: string;
    eol?: string;
    policy_source: string;
    policy_reviewed: string;
  };
};
export type Catalog = {
  language: Language;
  versions: Release[];
  fetched_at: string;
  warning: string;
  from_cache: boolean;
  stale: boolean;
};
export type Request = {
  action: string;
  language: Language | "";
  version: string;
  global: boolean;
  allow_selected: boolean;
  expected?: string;
  offline?: boolean;
  plan?: ImportPlan;
  components?: string[];
  certificate?: CertificateRequest;
};
export type CertificateRequest = {
  action: "local" | "export" | "untrust";
  host?: string;
  site_id?: number;
  thumbprint?: string;
};
export type CertificateInventory = {
  certificates: {
    names: string[]; thumbprint: string; expires: string;
  }[];
  sites: { id: number; name: string }[];
  iis_status?: string;
  trust_installed: boolean;
};
export type WindowsComponent = {
  id: string;
  name: string;
  group: "iis" | "vc" | "extras";
  detail: string;
  legacy: boolean;
  installation: { installed: boolean; version?: string; provided_by_v14?: boolean; path?: string };
  unavailable?: string;
  php_version?: string;
};
export type UpdateStatus = {
  language: Language;
  current: string;
  installed: string[];
  latest?: string;
  lts?: string;
  previous?: string;
  latest_update: boolean;
  lts_update: boolean;
  warning?: string;
  error?: string;
};
export type CommandResolution = {
  command: string;
  owner?: Language;
  global_version?: string;
  path_executable?: string;
  external_executables?: ExternalExecutable[];
  uses_shim: boolean;
  executable?: string;
  arguments?: string[];
  status: string;
  detail?: string;
};
export type ImportPlan = {
  manifest: { schema: number; tools: Partial<Record<Language, string>> };
  expected: Partial<Record<Language, string>>;
  entries: { language: Language; current: string; version: string; installed: boolean; problem?: string }[];
};
export type Operation = {
  id: string;
  request: Request;
  status: "running" | "succeeded" | "failed" | "canceled";
  phase: string;
  bytes: number;
  total: number;
  message: string;
  error_code?: string;
  hint?: string;
  started: string;
  finished?: string;
};
export type Setup = {
  version: string;
  cli_path: string;
  cli_exists: boolean;
  shims: Record<Language, boolean>;
  message: string;
};
export type Bridge = {
  Snapshot(): Promise<Snapshot>;
  Updates(offline: boolean): Promise<UpdateStatus[]>;
  Which(command: string): Promise<CommandResolution>;
  ExportEnvironment(): Promise<boolean>;
  PreviewImport(): Promise<ImportPlan | null>;
  Catalog(
    lang: Language,
    history: boolean,
    refresh: boolean,
    offline: boolean,
  ): Promise<Catalog>;
  Start(r: Request): Promise<string>;
  Operations(): Promise<Operation[]>;
  Cancel(id: string): Promise<void>;
  SetupInfo(): Promise<Setup>;
  WindowsComponents(): Promise<WindowsComponent[]>;
  CertificateInventory(): Promise<CertificateInventory>;
  CertificateInventoryElevated(): Promise<CertificateInventory>;
  OpenLocalHTTPS(host: string): Promise<void>;
  Documentation(topic: string): Promise<string>;
  OpenTerminal(): Promise<void>;
};
declare global {
  interface Window {
    go?: { main: { App: Bridge } };
  }
}
