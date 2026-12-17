# Verman — landing page e documentação

Astro + Tailwind CSS + Alpine.js (build CSP). Site estático, responsivo e em português, com fontes locais e capturas reais do aplicativo Windows. Os guias ficam em `src/data/docs.ts`.

## Rodar

Use Node 24 LTS e npm. Dentro desta pasta:

```powershell
npm ci --ignore-scripts
npm run dev
```

Abra o endereço local exibido no terminal, normalmente `http://127.0.0.1:4321`.

```powershell
npm run build
npm run preview
```

O site pronto fica em `dist/` desta pasta. O build verifica os tipos antes de gerar as páginas.

## Download do instalador

Antes de `dev` e `build`, o script prepara o logo e verifica o SHA-256 de todos os instaladores declarados em `src/data/product.json`. A versão declarada em `version` é o download principal. As versões da lista `legacy` aparecem em **Versões legadas**. Os arquivos vêm de `assets/installers/` ou, se ausentes nessa pasta, de `../dist/`. Para gerar o pacote na raiz do repositório:

```powershell
.\scripts\build-windows.ps1 -Version 0.6.7
```

Para usar outra localização para o instalador principal, informe o caminho completo e mantenha o `.sha256` ao lado:

```powershell
$env:VERMAN_INSTALLER_PATH = 'D:\Pacotes\Verman-Setup-0.6.7-windows-amd64.exe'
```

A cada versão distribuída, atualize `src/data/product.json` e copie o instalador e seu `.sha256` de `../dist/` para `assets/installers/`. Use a lista `legacy` para declarar as versões anteriores disponíveis para download. O build gera as cópias em `public/downloads/` e as inclui no site estático.

## Deploy no Coolify com Railpack

Selecione o repositório e a branch que contém a LP. O Railpack pode usar só esta pasta como contexto de build.

| Campo | Valor |
| --- | --- |
| Build strategy | Railpack |
| Site type | Static |
| Base directory | `/verman-frontend-lp` |
| Publish directory | `/dist` |
| Web server e porta | `nginx:alpine`, porta `80` |
| Install command | `npm ci --ignore-scripts` |
| Build command | `npm run build` |

Marque `RAILPACK_NODE_VERSION=24` e `SITE_URL` com a URL HTTPS do domínio como disponíveis durante o build. O site é gerado com o instalador versionado e o checksum.

Os pacotes disponíveis são prévias sem assinatura digital. A validação em Windows limpo e a verificação da licença comercial do compilador Inno continuam pendentes.

## Imagens e conteúdo

- Logo: fonte original em `../desktop/frontend/src/assets/verman-logo.png`. Para builds isolados, `assets/verman-logo.png` guarda a exportação de 256 px feita por `go run ./tools/windowsicon -out <diretório-temporário>`.
- As imagens em `public/screenshots/` são capturas do desktop Windows, feitas em perfil isolado. A versão de cada galeria consta em `proveniencia.json`.
- Não usam a prévia de navegador nem dados desenhados para parecerem capturas.
- Exemplos de versões na documentação ilustram o formato; o catálogo do Verman é a referência de disponibilidade.
- Menus, filtros, galeria e comandos para copiar usam Alpine.js. FAQ e conteúdo dos guias também funcionam sem JavaScript.
- As licenças das fontes locais acompanham o build em `licenses/fontes.txt`.
