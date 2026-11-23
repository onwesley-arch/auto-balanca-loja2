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
- Fonte de preço atual: `POLITICA_PRECO_PRODUTO.VALPRECOVAREJO` (empresa 1),
  com `VALPROMVAREJO` quando a promoção está vigente na data do Brasil
  (`America/Sao_Paulo` — o servidor está em Europe/Berlin).
- Filtros: `FLAGEXPBALANCA='T'`, `FLAGEXPBALANCAGRADE='T'`, `FLAGINATIVO='F'`,
  `FLAGBLOQUEIAVENDA='F'`; ordem por `IDCODBARPROD`.
- Pendência: 73 preços hortifruti divergem do CISS (o CISS aplica um fator
  que ainda não foi identificado). Investigar **somente com SELECT** no banco.
