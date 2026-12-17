# Começar a usar

## 1. Instale e configure o PATH

Abra o instalador e mantenha marcada a opção de adicionar a pasta `bin` ao PATH do usuário. Na instalação padrão, ela adiciona:

```text
C:\verman\bin
```

Se escolher outro destino, use a pasta `bin` indicada pelo instalador. O Windows procura comandos nas pastas do PATH. A pasta `bin` contém o comando `verman` e os shims, que encaminham comandos como `php`, `node` e `python` para a versão global da sua conta. Basta cadastrar essa pasta uma vez para todas as versões.

As ferramentas baixadas ficam em `C:\verman\tools\<ferramenta>\<versão>` na instalação padrão. A pasta `tools` acompanha o destino escolhido no instalador. Versões já instaladas em `%USERPROFILE%\.verman\installs` continuam disponíveis nesse local.

### Adicione a pasta manualmente, se necessário

Se a configuração automática falhar ou você tiver desmarcado a opção, use o caminho exibido pelo instalador.

1. No menu Iniciar, pesquise **Editar as variáveis de ambiente do sistema** e abra **Variáveis de Ambiente**.
2. Em **Variáveis de usuário**, selecione `Path` e clique em **Editar**. Se `Path` ainda não existir, clique em **Novo** nessa seção e crie a variável `Path` com o caminho da pasta `bin`.
3. No editor do `Path`, clique em **Novo** e adicione a pasta `bin`, caso ela ainda não esteja na lista. Preserve as outras entradas.
4. Confirme com **OK** nas janelas abertas.

### Reinicie o Windows

Depois de adicionar a pasta ao PATH, pelo instalador ou manualmente, conclua a instalação, salve seu trabalho e **reinicie o Windows**. Em seguida, abra o PowerShell e confira:

```powershell
Get-Command verman
verman --version
```

## 2. Escolha as versões

No desktop: **Ferramentas → Instalar**. Marque **Definir como versão global para minha conta Windows** para usar a versão em qualquer pasta.

Ou, no terminal:

```powershell
verman install php latest --global
php -v
verman install node lts --global
node --version
verman install python latest --global
python --version
```

Uma instalação sem a opção global só adiciona a versão à lista de instaladas. Para trocar o padrão por uma versão que já está instalada, use **Definir como global** ou `verman global <ferramenta> <versão>`. Os arquivos `.verman.toml` anteriores são preservados e a CLI usa a configuração global.

## Se não funcionar

Se o Windows não encontrar `verman` após o reinício, confira se o PATH do usuário contém a pasta `bin` do destino escolhido. Se encontrar o Verman e mostrar outra versão de uma ferramenta, use `verman doctor php` e `Get-Command php -All` para conferir a ordem de resolução. Entradas do PATH do sistema podem ter prioridade sobre os shims. Nesse caso, `verman exec -- php -v` usa a versão selecionada.

O desktop precisa de WebView2; o instalador avisa se estiver ausente. O PHP pode precisar do Visual C++ Redistributable x64. Para erros de certificado SSL/TLS, veja a seção de PHP em [Ferramentas e dependências](FERRAMENTAS.md). Para trocar o Python, desative o venv/Conda primeiro.

Não precisa instalar Go ou Node para usar o pacote pronto. Seus runtimes e projetos são preservados ao desinstalar o aplicativo.

Também disponíveis Bun, Go, .NET, Deno, Git, Rust, Composer, Yarn, pnpm, vcpkg e Chocolatey. Veja [Ferramentas e dependências](FERRAMENTAS.md).

Para atualizar versões, voltar à anterior ou levar seu ambiente para outro computador, consulte [Atualizações e transferência](ATUALIZACOES.md).

Mais detalhes: [Suporte](SUPORTE.md) · [Desktop e build](DESKTOP.md) · [CLI/JSON](CLI_JSON.md).
