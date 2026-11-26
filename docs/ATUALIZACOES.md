# Atualizações e transferência de ambiente

## Atualizar, testar e voltar

No desktop, abra **Atualizações**. A tabela compara a versão global, as instaladas e o catálogo. Para Node.js, a tabela também mostra o canal LTS. Confirme a versão desejada e, depois de concluir, rode seus testes com a nova seleção.

```powershell
verman outdated node
verman update node --lts
verman exec -- node --version
```

`update` escolhe a versão instalável mais recente do catálogo. `--lts` limita a escolha para Node.js. Se o canal escolhido oferecer apenas versões iguais ou mais antigas, a seleção permanece. A nova versão vira global após a validação da instalação. Para testar o npm que o Verman usará, rode `verman which npm` e `verman exec -- npm --version`.

Se precisar voltar, clique em **Voltar à versão anterior** ou execute:

```powershell
verman rollback node
```

O Verman guarda a última versão global de cada ferramenta. Ela precisa continuar instalada para restaurar. A restauração troca as duas seleções e funciona offline. Configurações que ainda não tiveram uma troca após a atualização para 0.6.0 não têm histórico para restaurar.

## Entender o PATH

Em **Diagnóstico → Resolução de comando**, pesquise `npm`, `php`, `cargo` ou outro comando. Compare o resultado no PATH do aplicativo com o executável usado pelo Verman. Na CLI, `verman which npm --json` inclui o shim, o Node selecionado e os argumentos de despacho, quando disponíveis. Para verificar aliases e funções da sessão PowerShell, use `Get-Command npm -All`.

## Levar suas versões para outro computador

Use **Atualizações → Transferir ambiente → Exportar JSON**. No outro PC, abra o arquivo e confira as versões antes de clicar em **Importar versões**.

```powershell
verman export --output verman-environment.json
verman import verman-environment.json --dry-run
verman import verman-environment.json
```

O arquivo contém IDs e versões globais exatas. A prévia consulta as instalações locais. A importação baixa o que falta e só publica as seleções depois que todas estiverem válidas. Se falhar, as seleções anteriores ficam ativas e os downloads já concluídos ficam instalados. Ferramentas ausentes do arquivo mantêm sua seleção. Composer precisa de PHP e Yarn de Node, incluídos no arquivo ou já selecionados globalmente e instalados.

## Migrar da 0.5.5

Feche o desktop antes de executar o novo instalador. Use o mesmo destino para reaproveitar a pasta `tools`. Se você vinha usando `.verman.toml`, consulte as versões antigas no arquivo e escolha qual será global em **Ferramentas** ou com `verman global <ferramenta> <versão>`. O arquivo antigo permanece no disco. A CLI e o desktop usam o padrão da conta Windows para todas as pastas.
