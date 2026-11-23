<?php
/**
 * AUTOMATIZACAO - Gerador do arquivo de balanca MGV6 (Toledo) a partir do CISS (ODBC/DB2).
 * Projeto independente, executado pelo Agendador de Tarefas do Windows.
 */

$raiz = __DIR__; // C:\xampp\htdocs\Auto
$env = array();
if (file_exists($raiz . '/.env')) {
    foreach (file($raiz . '/.env', FILE_IGNORE_NEW_LINES) as $linha) {
        $linha = trim($linha);
        if ($linha === '' || $linha[0] === '#' || strpos($linha, '=') === false) continue;
        list($k, $v) = explode('=', $linha, 2);
        $env[trim($k)] = trim($v);
    }
}
$dsn = $env['DB_DSN'] ?? 'CISSODBC';
$dbu = $env['DB_USER'] ?? 'INFOMAKER';
$dbp = $env['DB_PASS'] ?? '';

$c = @odbc_connect($dsn, $dbu, $dbp);
if (!$c) { fwrite(STDERR, "FALHA NA CONEXAO ODBC: " . odbc_errormsg() . "\n"); exit(1); }

$sql = "
SELECT g.IDCODBARPROD, g.IDPRODUTO, g.IDSUBPRODUTO, pp.VALPRECOVAREJO AS VALPRECO, pp.VALPROMVAREJO,
       pp.DTINIPROMOCAOVAR, pp.DTFIMPROMOCAOVAR, pp.IDEMPRESA, g.DIASVALIDADE,
       p.DESCRCOMPRODUTO, g.DESCRRESPRODUTO, p.EMBALAGEMSAIDA, p.EMBALAGEMENTRADA, p.IDSECAO, p.IDGRUPO, g.FLAGINATIVO, g.FLAGEXPBALANCAGRADE, p.IDSECAO,
       pgp.PERDESCONTO, pgp.VALPRECO AS VALPRECOPROMO, pg.DTINIPROMOCAO, pg.DTFIMPROMOCAO,
       p.FLAGIMPRIMEDATAEMBALAGEM, g.FLAGIMPRIMEDATAEMBALAGEMGRADE
FROM DBA.PRODUTO_GRADE g
JOIN DBA.PRODUTO p ON p.IDPRODUTO = g.IDPRODUTO
LEFT JOIN DBA.POLITICA_PRECO_PRODUTO pp ON pp.IDPRODUTO = g.IDPRODUTO AND pp.IDSUBPRODUTO = g.IDSUBPRODUTO AND pp.IDEMPRESA = 1
LEFT JOIN DBA.PROMOCAO_GESTAO_PRODUTO pgp ON pgp.IDPRODUTO = g.IDPRODUTO AND pgp.IDSUBPRODUTO = g.IDSUBPRODUTO AND pgp.IDPROMOCAO = 39 AND pgp.FLAGINATIVO = 'F'
LEFT JOIN DBA.PROMOCAO_GESTAO pg ON pg.IDPROMOCAO = 39 AND pg.FLAGINATIVO = 'F'
WHERE p.FLAGEXPBALANCA = 'T' AND g.FLAGEXPBALANCAGRADE = 'T' AND g.FLAGINATIVO = 'F'
  AND g.FLAGBLOQUEIAVENDA = 'F'
ORDER BY g.IDCODBARPROD, g.IDSUBPRODUTO
";
$r = @odbc_exec($c, $sql);
if (!$r) { fwrite(STDERR, "FALHA SQL: " . odbc_errormsg($c) . "\n"); exit(1); }

$latest = array();
while ($row = odbc_fetch_array($r)) {
    $key = $row['IDPRODUTO'] . '|' . $row['IDSUBPRODUTO'];
    if (!isset($latest[$key])) {
        $latest[$key] = $row;
    }
}

$linhas = array();
$hoje = (new DateTime('now', new DateTimeZone('America/Sao_Paulo')))->format('Y-m-d'); // data do Brasil (servidor esta em outro fuso)
foreach ($latest as $row) {
    $plu = str_pad((string)$row['IDCODBARPROD'], 6, '0', STR_PAD_LEFT);
    // Regra do CISS para a balanca (validada 961/961 contra o arquivo de referencia):
    // - promocao vigente na politica de preco -> usa VALPROMVAREJO
    // - promocao 39 (HORTIFRUT BANDEJAS) vigente -> aplica PERDESCONTO de PROMOCAO_GESTAO_PRODUTO
    $preco = (float)str_replace(',', '.', (string)$row['VALPRECO']);
    $promo = (float)str_replace(',', '.', (string)(isset($row['VALPROMVAREJO']) ? $row['VALPROMVAREJO'] : 0));
    $ini = substr(trim((string)(isset($row['DTINIPROMOCAOVAR']) ? $row['DTINIPROMOCAOVAR'] : '')), 0, 10);
    $fim = substr(trim((string)(isset($row['DTFIMPROMOCAOVAR']) ? $row['DTFIMPROMOCAOVAR'] : '')), 0, 10);
    if ($promo > 0 && $ini !== '' && $fim !== '' && $hoje >= $ini && $hoje <= $fim) {
        $preco = $promo; // promoção vigente hoje
    }
    $perDesc = (float)str_replace(',', '.', (string)(isset($row['PERDESCONTO']) ? $row['PERDESCONTO'] : 0));
    $iniG = substr(trim((string)(isset($row['DTINIPROMOCAO']) ? $row['DTINIPROMOCAO'] : '')), 0, 10);
    $fimG = substr(trim((string)(isset($row['DTFIMPROMOCAO']) ? $row['DTFIMPROMOCAO'] : '')), 0, 10);
    if ($perDesc > 0 && $iniG !== '' && $fimG !== '' && $hoje >= $iniG && $hoje <= $fimG) {
        $precoPromo = (float)str_replace(',', '.', (string)(isset($row['VALPRECOPROMO']) ? $row['VALPRECOPROMO'] : 0));
        $preco = $precoPromo > 0 ? $precoPromo : $preco * (1 - $perDesc / 100);
    }
    $precoStr = str_pad((string)(int)round($preco * 100), 6, '0', STR_PAD_LEFT);
    $val = (int)$row['DIASVALIDADE'];
    $valStr = str_pad((string)$val, 3, '0', STR_PAD_LEFT);
    $unit = (strtoupper((string)$row['EMBALAGEMSAIDA']) === 'KG') ? '0' : '1';
    // O CISS mantem a descricao exatamente como esta no banco (inclusive espacos duplos).
    $desc = trim((string)$row['DESCRRESPRODUTO']);
    if (strlen($desc) > 50) { $desc = substr($desc, 0, 50); }
    $desc = str_pad($desc, 50, ' ', STR_PAD_RIGHT);

    // flags[13] = DV (imprime data de validade) | flags[14] = DE (imprime data de embalagem)
    $flags = '000000000000000000000000000000000000000000000';
    $flags[13] = ($val > 0) ? '1' : '0';
    $imprimeEmb = (trim((string)(isset($row['FLAGIMPRIMEDATAEMBALAGEM']) ? $row['FLAGIMPRIMEDATAEMBALAGEM'] : '')) === 'T'
        || trim((string)(isset($row['FLAGIMPRIMEDATAEMBALAGEMGRADE']) ? $row['FLAGIMPRIMEDATAEMBALAGEMGRADE'] : '')) === 'T');
    $flags[14] = $imprimeEmb ? '1' : '0';

    $linhas[] = '01' . $unit . $plu . $precoStr . $valStr . $desc . $flags;
}

// Pasta de saida configuravel (leitura do .env)
$dirSaida = $env['DIR_SAIDA'] ?? $raiz . '/output';
@mkdir($dirSaida, 0777, true);
$conteudo = implode("\n", $linhas) . "\n";
file_put_contents($dirSaida . '/ITENSMGV.txt', $conteudo);

echo "Destino: " . $dirSaida . " | Registros: " . count($linhas) . "\n";
echo "Registros gerados: " . count($linhas) . "\n";
