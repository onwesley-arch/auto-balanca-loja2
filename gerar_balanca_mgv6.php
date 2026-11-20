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
       p.DESCRCOMPRODUTO, g.DESCRRESPRODUTO, p.EMBALAGEMSAIDA, p.EMBALAGEMENTRADA, p.IDSECAO, p.IDGRUPO, g.FLAGINATIVO, g.FLAGEXPBALANCAGRADE, p.IDSECAO
FROM DBA.PRODUTO_GRADE g
JOIN DBA.PRODUTO p ON p.IDPRODUTO = g.IDPRODUTO
LEFT JOIN DBA.POLITICA_PRECO_PRODUTO pp ON pp.IDPRODUTO = g.IDPRODUTO AND pp.IDSUBPRODUTO = g.IDSUBPRODUTO AND pp.IDEMPRESA = 1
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
$hoje = date('Y-m-d');
foreach ($latest as $row) {
    $plu = str_pad((string)$row['IDCODBARPROD'], 6, '0', STR_PAD_LEFT);
    // Regra do CISS para a balanca:
    // - promocao vigente hoje -> usa VALPROMVAREJO
    // - senao -> preço normal com desconto padrao de 20% (preco balanca)
    $preco = (float)str_replace(',', '.', (string)$row['VALPRECO']);
    $promo = (float)str_replace(',', '.', (string)(isset($row['VALPROMVAREJO']) ? $row['VALPROMVAREJO'] : 0));
    $ini = trim((string)(isset($row['DTINIPROMOCAOVAR']) ? $row['DTINIPROMOCAOVAR'] : ''));
    $fim = trim((string)(isset($row['DTFIMPROMOCAOVAR']) ? $row['DTFIMPROMOCAOVAR'] : ''));
    if ($promo > 0 && $ini !== '' && $fim !== '' && $hoje >= $ini && $hoje <= $fim) {
        $preco = $promo; // promoção vigente hoje
    }
    $precoStr = str_pad((string)(int)round($preco * 100), 6, '0', STR_PAD_LEFT);
    $val = (int)$row['DIASVALIDADE'];
    $valStr = str_pad((string)$val, 3, '0', STR_PAD_LEFT);
    $unit = (strtoupper((string)$row['EMBALAGEMSAIDA']) === 'KG') ? '0' : '1';
    $desc = trim((string)$row['DESCRRESPRODUTO']);
    $desc = preg_replace('/\s+/', ' ', $desc);
    if (strlen($desc) > 50) { $desc = substr($desc, 0, 50); }
    $desc = str_pad($desc, 50, ' ', STR_PAD_RIGHT);

    $flags = '000000000000000000000000000000000000000000000';
    $flags[13] = ($val > 0) ? '1' : '0';
    $flags[14] = '1';

    $linhas[] = '01' . $unit . $plu . $precoStr . $valStr . $desc . $flags;
}

// Pasta de saida configuravel (leitura do .env)
$dirSaida = $env['DIR_SAIDA'] ?? $raiz . '/output';
@mkdir($dirSaida, 0777, true);
$conteudo = implode("\n", $linhas) . "\n";
file_put_contents($dirSaida . '/ITENSMGV.txt', $conteudo);

echo "Destino: " . $dirSaida . " | Registros: " . count($linhas) . "\n";
echo "Registros gerados: " . count($linhas) . "\n";
