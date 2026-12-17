# Ferramentas disponíveis

Windows x64. Todas usam os mesmos comandos:

```powershell
verman list bun --available
verman install bun latest
verman install bun latest --global
bun --version
```

Troque `bun` pelo nome abaixo. `install --global` baixa se necessário e define a versão exata como padrão na conta Windows. O caminho padrão para os shims é `C:\verman\bin`. Veja como [configurar o PATH do usuário e reiniciar o Windows](PRIMEIROS_PASSOS.md).

| Nome no Verman | Comandos | Observação |
| --- | --- | --- |
| node | node, npm, npx | Aceita `latest` e `lts`. |
| php | php | PHP NTS; pode exigir Visual C++ Redistributable x64. |
| python | python, pip | Inclui venv; prefira `python -m pip`. |
| mysql | mysql, mysqld, mysqldump, mysqladmin | MySQL Community Server 8.4 LTS portátil. |
| bun | bun, bunx | Distribuição baseline x64. |
| go | go, gofmt | Usa a toolchain selecionada (`GOTOOLCHAIN=local`). |
| dotnet | dotnet | SDK .NET 5 ou posterior, com o runtime correspondente. |
| deno | deno | Runtime JavaScript/TypeScript. |
| git | git | MinGit portátil, sem Git Bash ou interface gráfica. |
| rust | rustc, rustdoc, cargo, rustup | Toolchain MSVC mínima; diretórios cargo/rustup próprios. |
| composer | composer | Selecione PHP antes: `verman install php latest --global`. |
| yarn | yarn, yarnpkg | Yarn moderno; selecione Node antes. |
| pnpm | pnpm | Executável nativo; os projetos podem precisar de Node. |
| vcpkg | vcpkg | Ferramenta e bundle oficiais; builds exigem Git/CMake/compiladores. |
| chocolatey | choco, chocolatey | CLI portátil isolada; não importa o Chocolatey existente. |

## Pacotes globais do npm

Ative a integração do Verman no PowerShell e instale o pacote com o npm da versão selecionada:

```powershell
verman init --shell powershell | Out-String | Invoke-Expression
npm install -g pm2
pm2 -v
```

Para ativar a integração em novos terminais, coloque a primeira linha no seu perfil do PowerShell (`$PROFILE`). No Git Bash, use `eval "$(verman init --shell bash)"` na sessão ou no arquivo de inicialização do shell.

O Verman usa `%USERPROFILE%\.verman\npm\<versão-do-node>` como prefixo do npm. A ativação põe esse diretório no PATH da sessão antes mesmo de instalar o primeiro pacote. Confira o destino com `npm prefix -g` e liste os pacotes com `npm ls -g --depth=0`.

Ao mudar a versão do Node, o hook troca o prefixo e o PATH no próximo prompt. Instale os pacotes desejados em cada versão. Ao voltar para uma versão anterior, os pacotes daquela versão voltam a ficar acessíveis. Os pacotes instalados antes em outro prefixo continuam lá e podem ser reinstalados com o npm da versão ativa.

## MySQL

O Verman instala o MySQL Community Server 8.4 LTS portátil, com o cliente e as ferramentas de administração e backup. Os passos abaixo criam uma instância de desenvolvimento local, iniciada pelo PowerShell. A instalação dos binários deixa a criação do banco e a configuração de serviços sob seu controle.

### Instale e confira os executáveis

Em **Ferramentas → MySQL**, clique em **Instalar** e marque **Definir como versão global para minha conta Windows**. Pela CLI, use:

```powershell
verman list mysql --available
verman install mysql latest --global
verman exec -- mysql --version
verman exec -- mysqld --version
```

`verman exec` chama a versão selecionada mesmo quando outro MySQL está no PATH. O comando `verman which mysqld` mostra qual executável o Verman vai usar.

### Inicialize uma pasta de dados

Use uma pasta nova dentro do seu perfil e fora da instalação gerenciada. Execute a inicialização uma única vez. O MySQL cria as tabelas de sistema e mostra uma senha temporária para `root@localhost` no console. Guarde essa senha para o primeiro acesso. Se a pasta já contiver um banco, preserve os arquivos e use uma pasta nova para esta instância.

```powershell
$dados = Join-Path $env:LOCALAPPDATA 'VermanMySQL\data'
New-Item -ItemType Directory -Path $dados -Force | Out-Null
verman exec -- mysqld --no-defaults --initialize --console "--datadir=$dados"
```

`--no-defaults` mantém esta instância independente de configurações MySQL de outras instalações. [Manual de inicialização do MySQL](https://dev.mysql.com/doc/refman/8.4/en/data-directory-initialization.html).

### Inicie o servidor e conecte-se

No primeiro PowerShell, inicie o servidor e deixe a janela aberta. A instância escuta em `127.0.0.1:3307`. Usar a porta 3307 permite manter uma instalação existente na porta padrão 3306. Se a 3307 já estiver ocupada, escolha outra porta livre e use o mesmo número nos comandos e na aplicação.

```powershell
$dados = Join-Path $env:LOCALAPPDATA 'VermanMySQL\data'
verman exec -- mysqld --no-defaults --console "--datadir=$dados" --bind-address=127.0.0.1 --port=3307 --mysqlx=OFF
```

Quando o console indicar `ready for connections`, abra outro PowerShell e conecte-se. Digite a senha temporária no prompt:

```powershell
verman exec -- mysql --no-defaults --protocol=TCP --host=127.0.0.1 --port=3307 --user=root --password
```

No prompt `mysql>`, escolha senhas próprias para os dois usuários e substitua os textos de exemplo antes de executar:

```sql
ALTER USER 'root'@'localhost' IDENTIFIED BY 'SUBSTITUA_PELA_SENHA_DO_ROOT';
CREATE DATABASE app_local CHARACTER SET utf8mb4;
CREATE USER 'app_local'@'127.0.0.1' IDENTIFIED BY 'SUBSTITUA_PELA_SENHA_DO_APP';
GRANT ALL PRIVILEGES ON app_local.* TO 'app_local'@'127.0.0.1';
EXIT;
```

Configure sua aplicação com host `127.0.0.1`, porta `3307`, banco `app_local` e usuário `app_local`. Guarde a senha da aplicação na configuração local do projeto. Confira a conexão com:

```powershell
verman exec -- mysql --no-defaults --protocol=TCP --host=127.0.0.1 --port=3307 --user=app_local --password --database=app_local --execute="SELECT VERSION(), DATABASE();"
```

### Faça backup e pare o servidor

Com o servidor em execução, salve o backup lógico do banco usando `--result-file`, que deixa a gravação do SQL a cargo do `mysqldump` no Windows:

```powershell
$backup = Join-Path $env:LOCALAPPDATA "VermanMySQL\app_local-$(Get-Date -Format yyyyMMdd-HHmmss).sql"
verman exec -- mysqldump --no-defaults --protocol=TCP --host=127.0.0.1 --port=3307 --user=root --password --single-transaction "--result-file=$backup" --databases app_local
```

Confira que o comando terminou com sucesso e guarde uma cópia em outro local. Para encerrar a instância, use a senha atual de `root`:

```powershell
verman exec -- mysqladmin --no-defaults --protocol=TCP --host=127.0.0.1 --port=3307 --user=root --password shutdown
```

Para usar o banco novamente, repita o comando que inicia o servidor com `--port=3307`, usando a mesma pasta de dados. Antes de trocar a versão do servidor, faça backup, pare a instância e confira o caminho de atualização suportado. A seleção global do Verman troca o executável usado nas próximas chamadas. As migrações de dados seguem as regras do MySQL. [Manual de atualização do MySQL](https://dev.mysql.com/doc/refman/8.4/en/upgrading.html).

Logo oficial disponibilizado pela [Oracle](https://www.mysql.com/about/legal/logos.html). Instruções de configuração no [manual MySQL para Windows](https://dev.mysql.com/doc/refman/8.4/en/windows-installation.html).

## SDK .NET

```powershell
verman list dotnet --available
verman install dotnet latest --global
verman exec -- dotnet --version
verman exec -- dotnet --list-sdks
```

A seleção global aponta para uma instalação x64. O próprio `dotnet` aplica as regras de versão e `rollForward` do `global.json`. Se o projeto exigir outro SDK, selecione uma versão compatível com `verman install dotnet <versão> --global`. Runtimes avulsos, .NET Framework e workloads como MAUI ficam fora deste provedor.

## PHP com erro de certificado SSL/TLS

Se PHP ou Composer informar `unable to get local issuer certificate` ou erro cURL 60, [baixe o cacert.pem](https://verman.jlacode.com.br/cacert.pem). O arquivo também está disponível na [origem oficial do cURL](https://curl.se/docs/caextract.html). Salve-o em uma pasta do seu perfil, por exemplo `%USERPROFILE%\.verman\installs\php\cacert\cacert.pem`.

No diretório do projeto, rode `verman exec -- php --ini` e abra o arquivo indicado em **Loaded Configuration File**. Ajuste as diretivas nas seções existentes do `php.ini`. Substitua o caminho de exemplo pelo caminho absoluto do arquivo que você salvou.

```ini
[curl]
curl.cainfo = "C:\Users\SEU_USUARIO\.verman\installs\php\cacert\cacert.pem"

[openssl]
openssl.cafile = "C:\Users\SEU_USUARIO\.verman\installs\php\cacert\cacert.pem"
```

Confira os valores com `verman exec -- php -i | Select-String 'curl.cainfo|openssl.cafile'` e repita o comando que falhou. Mantenha a verificação TLS habilitada.

## Composer e Yarn

```powershell
verman install node lts --global
verman install yarn latest --global
yarn --version
verman install php latest --global
verman install composer latest --global
composer --version
```

Yarn respeita o `packageManager` do `package.json`: se a versão selecionada divergir, o Verman pede a versão correta. Não altera o arquivo do projeto. Yarn Classic 1 não faz parte deste provedor.

Rust instala pelo rustup oficial com `--no-modify-path`. Não altera o rustup/Cargo já existente. Compilar executáveis MSVC pode exigir os **Visual Studio Build Tools com C++**, instalados separadamente.

vcpkg usa versões da ferramenta, por exemplo `2026.10.29` corresponde à tag `2026-10-29`. O bundle consulta o registro Git de portas quando necessário; instalar bibliotecas exige rede e ferramentas de build. Não instala compiladores automaticamente.

Chocolatey não executa seu instalador global. Pacotes solicitados posteriormente com `choco install` podem exigir administrador, instalar aplicações no sistema e ter requisitos de licença próprios. O Verman não eleva privilégios automaticamente. Remova/migre esses pacotes antes de remover a versão do Chocolatey; remover o Verman preserva suas instalações.

`list <ferramenta> --available` é a referência de versões instaláveis. Catálogos GitHub consultam até 30 releases com digest publicado; não cobrem todo o histórico. `latest` depende da origem. Falhas de rede podem usar cache com aviso; instalar/reparar exige rede. Detalhes: [Provedores](PROVEDORES.md).

## Créditos dos logos

Os arquivos originais são usados sem alterações para identificar as ferramentas. Logo do PHP por Colin Viebrock ([CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)), logo do Git por Jason Long ([CC BY 3.0](https://creativecommons.org/licenses/by/3.0/)), logo do Rust pela Rust Foundation ([política de marca e licença CC BY](https://rust-lang.org/policies/media-guide)) e logo do Composer por Max Grigorian.

| Arquivo | Origem |
| --- | --- |
| node-logo.svg | [Arquivo original](https://nodejs.org/static/logos/nodejsHex.svg) |
| php-logo.svg | [Arquivo original](https://www.php.net/images/logos/new-php-logo.svg) |
| python-logo.svg | [Arquivo original](https://s3.dualstack.us-east-2.amazonaws.com/pythondotorg-assets/media/files/python-logo-only.svg) |
| bun-logo.svg | [Arquivo original](https://bun.com/logo.svg) |
| go-logo.svg | [Arquivo original](https://go.dev/images/go-logo-blue.svg) |
| deno-logo.svg | [Arquivo original](https://deno.com/logo.svg) |
| git-logo.svg | [Arquivo original](https://git-scm.com/images/logos/downloads/Git-Icon-1788C.svg) |
| rust-logo.svg | [Arquivo original](https://raw.githubusercontent.com/rust-lang/rust/master/src/librustdoc/html/static/images/rust-logo.svg) |
| composer-logo.png | [Arquivo original](https://getcomposer.org/img/logo-composer-transparent2.png) |
| yarn-logo.svg | [Arquivo original](https://yarnpkg.com/img/yarn-favicon.svg) |
| chocolatey-logo.svg | [Arquivo original](https://img.chocolatey.org/logos/chocolatey-icon.svg) |
| pnpm-logo.svg | [Arquivo original](https://raw.githubusercontent.com/pnpm/pnpm.io/main/static/img/logos/pnpm-standard-no-text.svg) |
| vcpkg-logo.svg | [Arquivo original](https://vcpkg.io/assets/mark/mark.svg) |
| dotnet-logo.svg | [Arquivo original](https://raw.githubusercontent.com/dotnet/brand/main/logo/dotnet-logo.svg) |
