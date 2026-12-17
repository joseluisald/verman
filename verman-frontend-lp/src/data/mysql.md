O Verman instala o MySQL Community Server 8.4 LTS portátil, com o cliente e as ferramentas de administração e backup. Os passos abaixo criam uma instância de desenvolvimento local, iniciada pelo PowerShell. A instalação dos binários deixa a criação do banco e a configuração de serviços sob seu controle.

## Instale e confira os executáveis

Em **Ferramentas → MySQL**, clique em **Instalar** e marque **Definir como versão global para minha conta Windows**. Pela CLI, use:

```powershell
verman list mysql --available
verman install mysql latest --global
verman exec -- mysql --version
verman exec -- mysqld --version
```

`verman exec` chama a versão selecionada mesmo quando outro MySQL está no PATH. O comando `verman which mysqld` mostra qual executável o Verman vai usar.

## Inicialize uma pasta de dados

Use uma pasta nova dentro do seu perfil e fora da instalação gerenciada. Execute a inicialização uma única vez. O MySQL cria as tabelas de sistema e mostra uma senha temporária para `root@localhost` no console. Guarde essa senha para o primeiro acesso. Se a pasta já contiver um banco, preserve os arquivos e use uma pasta nova para esta instância.

```powershell
$dados = Join-Path $env:LOCALAPPDATA 'VermanMySQL\data'
New-Item -ItemType Directory -Path $dados -Force | Out-Null
verman exec -- mysqld --no-defaults --initialize --console "--datadir=$dados"
```

`--no-defaults` mantém esta instância independente de configurações MySQL de outras instalações. [Manual de inicialização do MySQL](https://dev.mysql.com/doc/refman/8.4/en/data-directory-initialization.html).

## Inicie o servidor e conecte-se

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

## Faça backup e pare o servidor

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
