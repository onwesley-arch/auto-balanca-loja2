# Regras do projeto Auto

## Banco de dados (DB2 / CISS) — LEITURA EXCLUSIVA

- **NUNCA** executar nada que altere o banco: sem GRANT, REVOKE, CREATE, DROP,
  ALTER, SET, INSERT, UPDATE, DELETE, COMMIT, ROLLBACK, CALL, nem criação de
  EVENT MONITOR, TRACE ou qualquer objeto/permissão.
- **SOMENTE** comandos de leitura: `SELECT` (e, se necessário, `EXPLAIN` somente
  leitura — evitar).
- O usuário do `.env` (`INFOMAKER`) é limitado: tentativas de GRANT/CREATE EVENT
  MONITOR já falharam com SQL0551N/SQL0552N. Não insistir.
- Não tentar capturar SQL do CISS por meios que alterem o sistema (ODBC Trace
  no registro, event monitors, procdump). Isso já foi tentado, falhou e travou
  o CISS. **NÃO repetir.**

## Arquivos

- Não criar, copiar, renomear nem apagar nada em `\\servidor\TOLEDO`. A leitura
  do `ITENSMGV.BAK` para comparação é permitida, mas não escrever.
- O gerador escreve somente em `C:\xampp\htdocs\Auto\ITENSMGV.txt` (via `DIR_SAIDA` no `.env`).

## Contexto da extração MGV6

- Objetivo: substituir o CISS gerando o `ITENSMGV.txt` de hora em hora.
- Fonte de preço: `POLITICA_PRECO_PRODUTO.VALPRECOVAREJO` (empresa 1), com
  `VALPROMVAREJO` quando a promoção está vigente na data do Brasil
  (`America/Sao_Paulo` — o servidor está em Europe/Berlin).
- Desconto hortifruti: vem da promoção **39 "HORTIFRUT BANDEJAS"**
  (`PROMOCAO_GESTAO`, `PROMOCAO_GESTAO_PRODUTO.PERDESCONTO`, vigorando entre
  `DTINIPROMOCAO` e `DTFIMPROMOCAO`, com `FLAGINATIVO='F'`). Se houver
  `VALPRECO` preenchido na promoção, usar esse valor; senão aplicar o
  `PERDESCONTO` sobre o preço já calculado (normal/promo vigente).
- **Regra validada: 961/961 preços idênticos ao CISS.** A única diferença
  versus o `.BAK` antigo é o PIRULITO 756 (`FLAGEXPBALANCA='F'`), que deve
  ficar fora conforme a regra de filtro.
- Filtros: `FLAGEXPBALANCA='T'`, `FLAGEXPBALANCAGRADE='T'`, `FLAGINATIVO='F'`,
  `FLAGBLOQUEIAVENDA='F'`; ordem por `IDCODBARPROD`.
- Descrição: manter **exatamente** como vem de `DESCRRESPRODUTO` (inclusive
  espaços duplos) — não colapsar espaços.
- Flags: `DV` = `DIASVALIDADE > 0`; `DE` = `FLAGIMPRIMEDATAEMBALAGEM='T'` ou
  `FLAGIMPRIMEDATAEMBALAGEMGRADE='T'` (validado 961/961).
- Nunca usar o arquivo do CISS como base da ferramenta — o dado vem do banco.
- Atenção: `\\servidor\TOLEDO\ITENSMGV.BAK` é reescrito pelo programa da balança;
  comparar preços por código, não por linha/posição.
