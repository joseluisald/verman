# Desktop e instalador Windows

O desktop usa Wails v2.17.1, React e TypeScript, com WebView2. O backend chama `internal/application`, `internal/installer` e `internal/config` diretamente; não interpreta stdout da CLI como protocolo. Não há conta, serviço remoto ou telemetria.

## Telas e uso

- **Visão geral:** runtimes instalados, seleções e resumo de diagnóstico.
- **Linguagens:** catálogo, histórico, busca, instalar, definir como global, verificar, reparar, recuperar e remover com confirmação.
- **Projetos:** seleção da pasta pelo diálogo nativo, versões locais/fallback e abertura de terminal com ambiente preparado.
- **Operações:** progresso, cancelamento e histórico da sessão. Uma operação por janela; locks nativos coordenam a CLI e outras janelas.
- **Diagnóstico:** esperado/encontrado, shims, instalação ausente e venv/Conda, sem executar runtimes.
- **Atualizações:** compara o catálogo com as versões locais, restaura uma versão global anterior e transfere o ambiente por JSON.
- **Configuração inicial e documentação:** guia offline e instruções executáveis para o PATH, CLI e instalação de ferramentas.
- **IIS e Visual C++:** habilita o IIS com CGI/FastCGI e console de gerenciamento e instala URL Rewrite 2.1, Application Request Routing 3.0 e PHP Manager for IIS 2.12. Também permite selecionar Visual C++ Redistributable x86 e x64 das famílias 2005 SP1, 2008 SP1, 2010 SP1, 2012 Update 4, 2013, 2015 Update 3 e v14 atual.

## Preparar IIS ou instalar o Visual C++

Em **IIS e Visual C++**, use **Selecionar kit IIS e PHP** ou marque os componentes individualmente. O kit inclui Visual C++ v14 x64, usado pelo PHP recente do Verman. Selecionar ARR inclui URL Rewrite. Selecionar uma extensão inclui a preparação do IIS. O v14 atual atende aplicações de Visual Studio 2017 em diante e atualiza a família de 2015. Escolha a edição de 2015 somente quando for necessário usar aquele pacote. As famílias até 2013 podem coexistir com a atual.

O Verman consulta o Registro do Windows para marcar os componentes instalados, inclusive as edições x86 e x64 do Visual C++. As caixas marcadas como **Instalado** ou **Atendido pelo v14** ficam fora do lote. Se houver um v14 anterior à geração do Visual Studio 2026 (14.50), a tela informa a versão detectada e mantém a opção de instalação do v14 atual. Use **Atualizar detecção** após instalar componentes fora do Verman.

Em **Hospedagem, publicação e banco de dados**, selecione apenas os componentes que o projeto usa.

- **Web Deploy 4.0** abre o instalador oficial para publicação e migração de sites. As opções de serviço remoto são escolhidas no instalador.
- **win-acme** instala o cliente portátil no perfil do Verman e mostra o caminho de `wacs.exe`. A emissão de certificados e a configuração de renovações são feitas separadamente. Para renovações elevadas, mantenha a cópia usada pelo agendador em um diretório protegido contra gravação por contas comuns.
- **Microsoft ODBC Driver 18** abre o instalador x64, que fornece drivers de 64 e 32 bits e apresenta os termos de licença.
- **SQLSRV e PDO_SQLSRV** incluem o ODBC quando necessário e instalam as DLLs NTS x64 apenas no PHP global do Verman confirmado no diálogo. O catálogo usa SQLSRV 5.13.3 para PHP 8.3 e 5.14.0 para PHP 8.4 a 8.6. O Verman valida o carregamento e ativa as extensões em `conf.d/40-verman-sqlsrv.ini`. No IIS, configure `PHP_INI_SCAN_DIR` da aplicação FastCGI para a pasta `conf.d` dessa instalação.
- **ASP.NET Core Hosting Bundle** instala o .NET 10 LTS e o módulo ASP.NET Core para IIS. Selecione esse pacote para hospedar aplicações ASP.NET Core destinadas ao .NET 10.

Ao confirmar a instalação, o Verman baixa os pacotes para uma pasta temporária e verifica o SHA-256 dos pacotes fixos ou a assinatura Authenticode da Microsoft no v14 atual. O Windows pode solicitar elevação em cada etapa. O lote aguarda cada instalador e informa falhas ou reinicialização pendente. Se a instalação parar, a tela de operações informa os componentes concluídos. Depois de reiniciar ou resolver o erro, selecione os componentes restantes.

A configuração vale para o computador. Para publicar um site PHP, instale a versão NTS desejada do PHP em **Ferramentas** e registre o caminho completo de `php-cgi.exe` no IIS para o site. O PHP Manager 2.12 exige .NET Framework 4.6.2 ou posterior. O projeto está arquivado e declara suporte limitado a PHP 8. Para PHP recente, a configuração de FastCGI no IIS está descrita no [manual do PHP para IIS](https://www.php.net/manual/en/install.windows.iis.php).

Fontes dos pacotes [URL Rewrite](https://www.iis.net/downloads/microsoft/url-rewrite), [Application Request Routing](https://www.iis.net/downloads/microsoft/application-request-routing), [PHP Manager](https://github.com/phpmanager/phpmanager/releases/tag/v2.12) e [Visual C++ Redistributable](https://learn.microsoft.com/en-us/cpp/windows/latest-supported-vc-redist/).

O desktop e a CLI compartilham a seleção global armazenada em `~/.verman/config.toml`. A opção global vale em qualquer pasta da conta Windows atual. **Abrir terminal** inicia um processo na pasta pessoal com o ambiente configurado.

A prévia no navegador usa dados de demonstração identificados. Não instala runtimes nem executa comandos da máquina. O executável Windows conecta a interface aos serviços reais.

## HTTPS de desenvolvimento local

1. Em **Certificados**, informe o domínio de desenvolvimento, como `meuapp.test`, e escolha um site existente no IIS. Se a lista estiver restrita, use **Consultar sites com permissão administrativa**.
2. Clique em **Preparar HTTPS local** e confirme as alterações. O Verman gera ou reaproveita um certificado, instala a confiança na autoridade local do Windows e associa o domínio a `127.0.0.1` no arquivo `hosts`. Ele cria ou atualiza o binding HTTPS com SNI na porta 443 do site escolhido. As alterações usam o UAC.
3. Quando a operação terminar, use **Abrir site HTTPS** para abrir o domínio local.

Se o domínio já apontar para outro IP no `hosts` ou estiver em outro site IIS, o Verman informa o conflito para revisão. Um binding existente que atende a todos os endereços só é reaproveitado se estiver associado a um certificado de desenvolvimento do Verman ou do mkcert. Para usar o certificado em outro servidor de desenvolvimento, escolha **Somente gerar certificado** e depois **Exportar PFX**. A senha é informada no console do Windows.

A autoridade usa uma chave privada não exportável. O Verman reaproveita certificados válidos da mesma autoridade e emite um novo quando faltarem até 14 dias para vencer. Em **Confiança no Windows**, você pode remover a confiança da autoridade local.

Os fluxos com UAC, confiança e binding devem ser verificados em uma VM Windows com IIS. [Certificados no IIS](https://learn.microsoft.com/en-us/iis/manage/configuring-security/how-to-set-up-ssl-on-iis)

## Compilar

Use o Go de `go.mod`, Node compatível com Vite e o compilador Inno Setup. As versões npm estão fixadas no package-lock. Não é necessário instalar a CLI do Wails globalmente.

O build reconhece `npm.exe` do Verman e `npm.cmd` do Node tradicional. Se usar Verman, selecione Node com `verman install node lts --global` e confira `npm --version`. Não precisa instalar outro Node para obter `npm.cmd`.

O logo é exportado automaticamente para ICO em vários tamanhos e incorporado ao executável do desktop antes de empacotar. O instalador, suas telas, o desinstalador e os atalhos do aplicativo usam o mesmo logo. Para criar o atalho, marque **Criar atalho na área de trabalho** no instalador. O ícone e as imagens são instalados em `{app}\assets`.

```powershell
& ./scripts/build-windows.ps1 -Version 0.6.4 -InnoCompiler 'CAMINHO\ISCC.exe'
```

O script executa npm ci/build, compila CLI e desktop com tags desktop/production, prepara shims em uma pasta do payload (sem mudar o PATH da máquina), renderiza a documentação HTML e compila o instalador. `-SkipInstaller` permite gerar somente o payload. `-SkipNpmInstall` reutiliza dependências já instaladas quando o lockfile não mudou.

Os bundles de frontend são gerados e ignorados no Git; compile a interface antes de compilar/distribuir o desktop. O `.gitkeep` permite compilar os testes Go em um checkout novo, mas não substitui o build da UI. O compilador Inno Setup 7.1.1 usado na revisão local identificou a edição como “Non-commercial use only”; verifique/adquira a licença aplicável antes de produzir uma distribuição comercial. Essa licença do compilador é independente da licença do aplicativo e de suas bibliotecas.

O instalador gerado fica em `dist/Verman-Setup-0.6.4-windows-amd64.exe` e o checksum fica ao lado. O payload em `dist/windows/payload` também pode ser usado para revisão. O build não gera executáveis na raiz.

Para desenvolver a interface:

```powershell
cd desktop/frontend
npm ci --ignore-scripts
npm run dev
```

## Instalar, atualizar e remover

O instalador usa `C:\verman` por padrão e roda na conta atual, sem solicitar elevação. Se a política do Windows bloquear a gravação nessa pasta, escolha um diretório em que sua conta possa gravar.

Deixe marcada a opção de adicionar a pasta `bin` ao PATH do usuário. Na instalação padrão, o caminho é **`C:\verman\bin`**. Ferramentas no PATH do sistema podem ter prioridade. Use `verman exec -- php -v` para executar a versão selecionada. Se mudar a pasta de instalação, use a subpasta `bin` dela. Reabra o terminal e o editor e confira `verman --version`.

A CLI, o desktop e os shims do pacote armazenam novas versões em `<pasta do Verman>\tools\<ferramenta>\<versão>`. As versões já instaladas em `%USERPROFILE%\.verman\installs` continuam lá e aparecem na listagem. Se a mesma versão estiver nas duas pastas, a pasta `tools` tem prioridade. A CLI avulsa continua usando `%USERPROFILE%\.verman\installs`. O perfil também guarda a configuração global e o cache de catálogos.

A detecção de WebView2 é local. Se estiver ausente, o assistente informa a dependência e oferece a página oficial; nenhum componente externo é baixado/executado silenciosamente como administrador. A CLI e os guias continuam disponíveis.

Se os comandos ainda não forem reconhecidos ou continuarem na versão antiga após reabrir o terminal/editor, reinicie o PC e teste novamente. Esse procedimento funcionou no teste relatado pelo usuário. Se persistir, confira o PATH e execute `verman doctor`.

Para migrar da edição instalada para todos os usuários, desinstale a edição antiga em **Aplicativos instalados** antes de instalar a nova. Se sobrar uma entrada no PATH do sistema, remova apenas a pasta `bin` da instalação antiga. Essa alteração pode exigir administrador. Os runtimes e os projetos são preservados. Para atualizar edições por usuário, execute o instalador novo com o desktop fechado. A configuração do PATH preserva entradas anteriores e faz backup. A desinstalação retira a entrada exata dos shims quando ela foi configurada pelo instalador, remove arquivos/atalhos registrados e preserva as ferramentas em `tools`, os dados em `~/.verman` e os projetos. Para voltar a usar as ferramentas de `tools` após reinstalar, escolha o mesmo destino. Backups/dados adicionais não registrados podem permanecer na pasta do aplicativo. O PATH dos processos já abertos não pode ser atualizado pelo desinstalador.

## Validação e limites

Testes locais devem usar diretórios e perfis temporários. Não altere o PATH/perfil real nem desinstale runtimes do usuário para verificar uma mudança. Os critérios pendentes de pesquisa com usuários e de Windows limpo estão no ROADMAP_PRODUTO.md; compilar um instalador não substitui esses testes.

O executável/instalador local ainda não tem assinatura de publicação. A disponibilidade do WebView2 sem ele instalado, os fluxos de UAC, instalação/atualização/remoção e acessibilidade com leitor de tela precisam ser avaliados em VMs Windows limpas antes de um lançamento público.

A landing page foi autorizada e implementada em `verman-frontend-lp`, com Astro, Tailwind CSS e Alpine.js, guias simples e capturas reais do desktop. Consulte o README dessa pasta para rodar localmente e preparar os downloads. Os critérios de release público continuam pendentes.
