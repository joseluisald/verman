# Mapeamento para Linux

O escopo atual de instalação é Windows/amd64. A primeira entrega proposta para Linux é a CLI nativa em Linux/amd64 com glibc, depois de validar Node.js, Go e .NET em Ubuntu e Debian. ARM64, musl e o aplicativo desktop ficam para etapas próprias.

Verificação inicial no Windows: `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...` compilou. A execução nativa e os fluxos de instalação seguem pendentes.

## Núcleo, ativação e distribuição

| Área | O que já existe | Trabalho para Linux |
| --- | --- | --- |
| Plataforma e catálogo | `installer.Platform`, metadados, cache por plataforma e provedores separados. `install.go`, `catalog.go` e os provedores aplicam `windowsTarget`. | Declarar suporte por provedor e combinação de arquitetura e distribuição. Usar a mesma matriz no catálogo, na instalação, no reparo e no erro de plataforma. Validar o layout e os hashes antes de publicar cada instalação. |
| Arquivos e transações | Extração ZIP/TAR, locks, journal, `os.Root` e implementação Unix de lock e substituição. | Validar permissões executáveis, troca atômica e recuperação em Linux real. Os arquivos TAR que trazem links precisam de política de contenção específica. Se for necessário recriar links conhecidos, validar alvos relativos dentro da raiz e rejeitar escapes e links de tipos inesperados. |
| Ativação e shims | Renderização de `env` para sh/Bash, hook Bash e despacho compartilhado por `exec`. `internal/shims` ainda cria nomes terminados em `.exe`. | Criar shims sem sufixo, com modo executável e manifesto verificado. Tomar cuidado com scripts com shebang e links de npm/npx. Testar precedência, limpeza de variáveis, argumentos e código de saída em Bash e sh nativos. Manter instalação e configuração no perfil do usuário. |
| Binários externos | Diagnóstico comum percorre entradas absolutas do PATH e separa executáveis externos dos gerenciados. | Cobrir binários de distribuição e gerenciadores externos como fixtures no PATH. Preservar links legítimos, precedência do shell e regras de permissões POSIX. |
| Entrega e desktop | `tools/release` gera somente ZIP Windows, o instalador usa Inno Setup e o entrypoint Wails tem build tag `windows`. | Distribuir a primeira CLI em tar.gz com checksum, sem sudo ou edição automática de perfis. Planejar o desktop depois da CLI, com bootstrap Wails, terminal, diálogos e dependências gráficas verificados na matriz de distribuições. |

## Ordem dos provedores

1. **Node.js e Go.** Usar os binários Linux dos distribuidores e os checksums publicados. No Node.js, verificar links do pacote, layout `bin/` e execução isolada de npm/npx. No Go, usar o arquivo tar.gz oficial e preservar `GOTOOLCHAIN=local`. [Downloads do Node.js](https://nodejs.org/en/download), [instalação oficial do Go](https://go.dev/doc/install).
2. **.NET.** Escolher o SDK Linux nos metadados de releases Microsoft, verificar SHA-512 e mapear o host `dotnet`. Validar dependências de sistema das distribuições, `DOTNET_ROOT`, SDKs lado a lado e resolução de `global.json`. [Instalação do .NET em Linux](https://learn.microsoft.com/en-us/dotnet/core/install/linux).
3. **Segunda leva.** Avaliar Python, Bun, Deno, pnpm, Yarn, Composer, Rust e vcpkg por disponibilidade de artefato, checksum, dependências e layout. Composer depende do PHP gerenciado, Yarn depende de Node.js, e Rust/vcpkg precisam de validação de toolchain no ambiente alvo.
4. **PHP, Git e Chocolatey.** Definir uma estratégia explícita para PHP antes de prometer versões exatas. A distribuição oficial atual do Verman é PHP Windows NTS, e no Unix a documentação do PHP cobre compilação e opções por sistema. Para Git, escolher um provedor Linux independente de MinGit. Manter Chocolatey fora da matriz Linux. [PHP em sistemas Unix](https://www.php.net/manual/en/install.unix.php).

## Critérios de aceite da primeira entrega

- Executar `go test ./...` e `go vet ./...` em Linux nativo e manter a suíte Windows/amd64.
- Em VMs ou runners Linux limpos, validar download com checksum, instalação de duas versões exatas, seleção global, `doctor`, `which`, `exec`, shims, reparo, recuperação e remoção. Usar perfis isolados e validar convivência com binários da distribuição.
- Testar paths com espaços, symlinks, permissões, operações concorrentes, cancelamento e saída offline antes de habilitar distribuição. Uma compilação cruzada confirma compatibilidade de compilação.
