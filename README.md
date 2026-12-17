# Verman

Gerencie Node.js, PHP, Python, MySQL, Bun, Go, .NET, Deno, Git, Rust, Composer, Yarn, pnpm, vcpkg e Chocolatey no Windows x64 pela CLI ou pelo desktop.

## Instalar

1. Abra `dist/Verman-Setup-0.6.8-windows-amd64.exe`.
2. Deixe marcada a opção de adicionar a pasta `bin` ao PATH do usuário.
3. Depois de configurar o PATH, conclua a instalação e reinicie o Windows.

A CLI e o desktop são instalados por padrão em `C:\verman`, sem solicitação de elevação. A entrada adicionada ao PATH do usuário é:

```text
C:\verman\bin
```

Se escolher outra pasta de instalação, use a subpasta `bin` dela. Ela contém o comando `verman` e os shims que chamam as versões globais selecionadas. Se a configuração automática falhar ou você desmarcar a opção, siga os [passos para adicionar a pasta ao PATH do usuário](docs/PRIMEIROS_PASSOS.md#adicione-a-pasta-manualmente-se-necessário).

Novas versões ficam em `C:\verman\tools\<ferramenta>\<versão>` por padrão. Se escolher outro destino, a subpasta `tools` acompanha a instalação. As versões que já estão em `%USERPROFILE%\.verman\installs` continuam disponíveis no mesmo local.

Após reiniciar, confira no PowerShell:

```powershell
verman --version
```

## Usar

No terminal:

```powershell
verman install php latest --global
php -v
verman install node lts --global
node --version
verman install python latest --global
python --version
```

Ou abra **Verman** no menu Iniciar: **Ferramentas → Instalar** e marque a opção global.

Para consultar versões: `verman list bun --available`. Troque `bun` pelo nome da ferramenta. Composer exige PHP selecionado; Yarn exige Node. Se aparecer erro de certificado no PHP, veja [como configurar o cacert.pem](docs/FERRAMENTAS.md#php-com-erro-de-certificado-ssltls). [Ferramentas e dependências](docs/FERRAMENTAS.md).

`install` baixa uma versão. Adicione `--global` para usá-la em qualquer pasta da sua conta Windows. Os shims consultam a seleção global a cada execução. Arquivos `.verman.toml` antigos ficam no disco e deixam de definir versões.

Para MySQL, veja como [instalar os executáveis, iniciar e usar um banco local](docs/FERRAMENTAS.md#mysql).

## Atualizar e levar o ambiente para outro PC

No desktop, abra **Atualizações**. Na CLI, use `verman outdated`, `verman update node --lts` e `verman rollback node`. Para entender a resolução de um comando, use `verman which npm`. O arquivo de `verman export --output verman-environment.json` pode ser conferido no outro PC com `verman import verman-environment.json --dry-run`. [Guia de atualizações e transferência](docs/ATUALIZACOES.md).

## Se aparecer outra versão

Após reiniciar o Windows, confira se a pasta `bin` da instalação está no PATH do usuário. Entradas do PATH do sistema podem ter prioridade. Use `verman exec -- php -v` para rodar o PHP selecionado. Para conferir a ordem de resolução, execute:

```powershell
verman doctor php
Get-Command php -All
```

## Gerar o instalador

Tenha Go (versão do `go.mod`), Node/npm e Inno Setup. Na raiz:

```powershell
.\scripts\build-windows.ps1 -Version 0.6.8
```

O script gera interface, CLI, desktop, documentação e instalador em `dist`. O build sozinho não altera o PATH. Passo a passo: [COMO_GERAR_INSTALADOR.txt](COMO_GERAR_INSTALADOR.txt).

## Documentação

- [Primeiros passos](docs/PRIMEIROS_PASSOS.md)
- [Suporte e offline](docs/SUPORTE.md)
- [Desktop e build](docs/DESKTOP.md)
- [Comandos JSON e códigos de saída](docs/CLI_JSON.md)
- [Provedores, histórico e plataformas](docs/PROVEDORES.md)
- [Roadmap e validações pendentes](ROADMAP_PRODUTO.md)

O desktop precisa de WebView2. PHP pode precisar de Visual C++ Redistributable x64. Desative venv/Conda antes de trocar Python. Desinstalar o aplicativo preserva runtimes e projetos.

O pacote local é para revisão. Assinatura, validação em Windows limpo e licença comercial do compilador Inno continuam pendentes.

## Landing page

O site e os guias estão em [verman-frontend-lp](verman-frontend-lp/README.md), com Astro, Tailwind CSS, Alpine.js e capturas reais do desktop. Na pasta, execute `npm ci --ignore-scripts` e `npm run dev`. Para gerar o site estático, use `npm run build`. O instalador da LP é versionado em `verman-frontend-lp/assets/installers/`. Nenhuma hospedagem é publicada automaticamente.
