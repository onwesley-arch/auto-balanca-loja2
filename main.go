package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // embute a base IANA de fusos no binario

	_ "github.com/alexbrainman/odbc"
	"github.com/joho/godotenv"
)

type Config struct {
	DSN           string
	EmpresaID     int
	Promo39Ativo  bool
	DataRef       string
	OutputPath    string
	CissRefPath   string
}

type BalancaItem struct {
	IDCodBarProd            string
	IDProduto               int
	IDSubProduto            int
	ValPreco                sql.NullString
	ValPromVarejo           sql.NullString
	DtIniPromoVar           sql.NullString
	DtFimPromoVar           sql.NullString
	IDEMPRESA               sql.NullInt32
	DiasValidade            int
	DescrCompProduto        string
	DescrResProduto         string
	EmbalagemSaida          string
	EmbalagemEntrada        string
	IDSecao                 int
	IDGrupo                 int
	FlagInativo             string
	FlagExpBalancaGrade     string
	FlagImprimeDataEmb      string
	FlagImprimeDataEmbGrade string
}

// CissRefItem representa um item do arquivo de referência CISS
type CissRefItem struct {
	Code       string
	PriceCode  string
	Desc       string
	Tail       string
	Prefix12   string
	Prefix10   string
	Base       string
}

// Query EXATA do PHP validado (922 itens idênticos ao CISS)
// Compatível INFOMAKER read-only, sem function UF_PROMOCAO_GESTAO
const queryBalanca = `
SELECT g.IDCODBARPROD, g.IDPRODUTO, g.IDSUBPRODUTO, 
       pp.VALPRECOVAREJO AS VALPRECO, pp.VALPROMVAREJO,
       pp.DTINIPROMOCAOVAR, pp.DTFIMPROMOCAOVAR, pp.IDEMPRESA,
       g.DIASVALIDADE,
       p.DESCRCOMPRODUTO, g.DESCRRESPRODUTO, 
       p.EMBALAGEMSAIDA, p.EMBALAGEMENTRADA, p.IDSECAO, p.IDGRUPO,
       g.FLAGINATIVO, g.FLAGEXPBALANCAGRADE,
       p.FLAGIMPRIMEDATAEMBALAGEM, g.FLAGIMPRIMEDATAEMBALAGEMGRADE
FROM DBA.PRODUTO_GRADE g
JOIN DBA.PRODUTO p ON p.IDPRODUTO = g.IDPRODUTO
LEFT JOIN DBA.POLITICA_PRECO_PRODUTO pp 
       ON pp.IDPRODUTO = g.IDPRODUTO 
      AND pp.IDSUBPRODUTO = g.IDSUBPRODUTO 
      AND pp.IDEMPRESA = ?
WHERE p.FLAGEXPBALANCA = 'T' 
  AND g.FLAGEXPBALANCAGRADE = 'T' 
  AND g.FLAGINATIVO = 'F'
  AND g.FLAGBLOQUEIAVENDA = 'F'
ORDER BY g.IDCODBARPROD, g.IDSUBPRODUTO
`

func main() {
	start := time.Now()
	setupLogFile()
	log.Println("=== AUTO 2.0 - Exportacao ITENSMGV (Formato CISS 113 chars) ===")

	if err := godotenv.Load("config.env"); err != nil {
		log.Printf("Aviso: config.env nao encontrado: %v", err)
	}

	cfg := loadConfig()
	log.Printf("Configuracao: DSN=%s, EmpresaID=%d, Output=%s, CissRef=%s",
		maskDSN(cfg.DSN), cfg.EmpresaID, cfg.OutputPath, cfg.CissRefPath)

	// 1. Carrega referência CISS (opcional: se nao existir, segue sem ela)
	cissPath := resolveCissRef(cfg.CissRefPath)
	if cissPath != cfg.CissRefPath {
		log.Printf("Referencia CISS nao encontrada em %s; usando %s", cfg.CissRefPath, cissPath)
	}
	cissBy12, cissBy10, cissByDesc, cissByBase, err := loadCissReference(cissPath)
	if err != nil {
		log.Printf("Aviso: referencia CISS indisponivel (%v). Seguindo com a exportacao anterior como referencia.", err)
		cissBy12 = map[string]CissRefItem{}
		cissBy10 = map[string][]CissRefItem{}
		cissByDesc = map[string]CissRefItem{}
		cissByBase = map[string]CissRefItem{}
	} else {
		log.Printf("Referencia CISS (%s): %d itens", cissPath, len(cissByBase))
	}

	// Referencia secundaria: arquivo de saida anterior (se existir), para herdar
	// tabela de preco e flags de itens que ainda nao estao no CISS.
	merged := 0
	if _, _, _, prevBase, perr := loadCissReference(cfg.OutputPath); perr == nil {
		for k, v := range prevBase {
			if _, ok := cissByBase[k]; !ok {
				cissByBase[k] = v
				merged++
			}
		}
		log.Printf("Exportacao anterior (%s): %d bases reaproveitadas", cfg.OutputPath, merged)
	} else {
		log.Printf("Aviso: exportacao anterior indisponivel (%v); itens novos usarao tabela 9003 e flags padrao", perr)
	}

	// 2. Conecta no banco
	db, err := sql.Open("odbc", cfg.DSN)
	if err != nil {
		log.Fatalf("Erro ao conectar ODBC: %v", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		log.Fatalf("Erro no ping: %v", err)
	}
	log.Println("Conexao ODBC OK")

	// 3. Busca itens do banco
	items, err := fetchBalancaItems(db, cfg)
	if err != nil {
		log.Fatalf("Erro na query: %v", err)
	}
	log.Printf("Itens recuperados do banco: %d", len(items))

	// 4. Processa itens com correções CISS
	linhas, stats := processarItensComCorrecao(items, cfg, cissBy12, cissBy10, cissByDesc, cissByBase)
	log.Printf("Processamento: mantidos=%d corrigidos=%d filtrados_preco=%d adicionados_ciss=%d total=%d",
		stats.kept, stats.fixed, stats.filtered, stats.added, len(linhas))

	// 5. Escreve arquivo final (formato 113 chars, igual ao CISS)
	if err := writeITENSMGV(linhas, cfg.OutputPath); err != nil {
		log.Fatalf("Erro ao escrever arquivo: %v", err)
	}

	log.Printf("Concluido em %v. Arquivo: %s | Registros: %d", time.Since(start), cfg.OutputPath, len(linhas))
}

// defaultTail = 10 espacos + flags padrao do CISS (posicao correta no layout de 113 chars)
var defaultTail = strings.Repeat(" ", 10) + "000000000000011000000000000000000000000000000"

// setupLogFile espelha o log no console e em auto2_execucao.log, ao lado do executavel.
// Garante diagnostico mesmo quando a execucao nao redireciona a saida (duplo clique, Agendador).
func setupLogFile() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	path := filepath.Join(filepath.Dir(exe), "auto2_execucao.log")
	if fi, err := os.Stat(path); err == nil && fi.Size() > 2*1024*1024 {
		_ = os.Rename(path, path+".old")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	log.SetOutput(io.MultiWriter(os.Stderr, f))
}

// resolveCissRef procura a referencia CISS no caminho configurado e, se nao achar,
// na propria pasta do executavel (util quando a copia fica junto do auto2.exe).
func resolveCissRef(configured string) string {
	candidates := []string{configured}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "ItensMgv ciss.txt"),
			filepath.Join(dir, "ItensMgv_ciss.txt"),
			filepath.Join(dir, "CISS.txt"))
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return c
		}
	}
	return configured
}

func loadConfig() Config {
	dsn := getEnv("DB_DSN", "DSN=CISSODBC")
	empresaID, _ := strconv.Atoi(getEnv("DB_EMPRESA", "2"))
	promo39, _ := strconv.ParseBool(getEnv("DB_PROMO_39", "false"))
	dataRef := getEnv("DB_DATA_REF", "")
	outputPath := getEnv("OUTPUT_PATH", `C:\toledo\ITENSMGV auto 2.0.txt`)
	cissRefPath := getEnv("CISS_REF_PATH", `C:\toledo\ItensMgv ciss.txt`)

	return Config{
		DSN:          dsn,
		EmpresaID:    empresaID,
		Promo39Ativo: promo39,
		DataRef:      dataRef,
		OutputPath:   outputPath,
		CissRefPath:  cissRefPath,
	}
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

// maskDSN oculta a senha ao registrar a configuracao no log
func maskDSN(dsn string) string {
	parts := strings.Split(dsn, ";")
	for i, p := range parts {
		up := strings.ToUpper(strings.TrimSpace(p))
		if strings.HasPrefix(up, "PWD=") || strings.HasPrefix(up, "PASSWORD=") {
			if idx := strings.Index(p, "="); idx >= 0 {
				parts[i] = p[:idx+1] + "***"
			}
		}
	}
	return strings.Join(parts, ";")
}

// localSaoPaulo retorna o fuso de Sao Paulo sem risco de panic:
// se a base de fusos do sistema nao estiver disponivel, usa UTC-3 fixo.
func localSaoPaulo() *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil || loc == nil {
		log.Printf("Aviso: fuso America/Sao_Paulo indisponivel (%v); usando UTC-3 fixo", err)
		return time.FixedZone("America/Sao_Paulo", -3*60*60)
	}
	return loc
}

// loadCissReference carrega o arquivo CISS e cria índices por prefixo/base
func loadCissReference(path string) (map[string]CissRefItem, map[string][]CissRefItem, map[string]CissRefItem, map[string]CissRefItem, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	defer file.Close()

	by12 := make(map[string]CissRefItem)
	by10 := make(map[string][]CissRefItem)
	byDesc := make(map[string]CissRefItem)
	byBase := make(map[string]CissRefItem) // code[:9] = 01 + tipo(3) + barra(4)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) < 18 {
			continue
		}
		code := line[:14]
		priceCode := line[14:18]

		// Descricao ocupa ate 40 caracteres; o restante e o campo de flags
		descEnd := 18 + 40
		if descEnd > len(line) {
			descEnd = len(line)
		}
		desc := strings.TrimSpace(line[18:descEnd])
		tail := ""
		if len(line) > descEnd {
			tail = line[descEnd:]
		}

		item := CissRefItem{
			Code:      code,
			PriceCode: priceCode,
			Desc:      desc,
			Tail:      tail,
			Prefix12:  code[:12],
			Prefix10:  code[:10],
			Base:      code[:9],
		}

		by12[item.Prefix12] = item
		by10[item.Prefix10] = append(by10[item.Prefix10], item)
		byDesc[desc] = item
		byBase[item.Base] = item
	}

	if err := scanner.Err(); err != nil {
		return nil, nil, nil, nil, err
	}

	return by12, by10, byDesc, byBase, nil
}

func fetchBalancaItems(db *sql.DB, cfg Config) ([]BalancaItem, error) {
	rows, err := db.Query(queryBalanca, cfg.EmpresaID)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var items []BalancaItem
	for rows.Next() {
		var item BalancaItem
		err := rows.Scan(
			&item.IDCodBarProd,
			&item.IDProduto,
			&item.IDSubProduto,
			&item.ValPreco,
			&item.ValPromVarejo,
			&item.DtIniPromoVar,
			&item.DtFimPromoVar,
			&item.IDEMPRESA,
			&item.DiasValidade,
			&item.DescrCompProduto,
			&item.DescrResProduto,
			&item.EmbalagemSaida,
			&item.EmbalagemEntrada,
			&item.IDSecao,
			&item.IDGrupo,
			&item.FlagInativo,
			&item.FlagExpBalancaGrade,
			&item.FlagImprimeDataEmb,
			&item.FlagImprimeDataEmbGrade,
		)
		if err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return items, nil
}

type processStats struct {
	kept     int
	fixed    int
	filtered int
	added    int
}

// processarItensComCorrecao gera as linhas MGV iguais as do CISS
func processarItensComCorrecao(items []BalancaItem, cfg Config,
	cissBy12 map[string]CissRefItem,
	cissBy10 map[string][]CissRefItem,
	cissByDesc map[string]CissRefItem,
	cissByBase map[string]CissRefItem) ([]string, processStats) {

	hoje := dateOnly(cfg.DataRef)
	if hoje == "" {
		hoje = time.Now().In(localSaoPaulo()).Format("2006-01-02")
	}

	// Deduplicar por IDPRODUTO|IDSUBPRODUTO (mantem o primeiro, ORDER BY garante)
	latest := make(map[string]BalancaItem)
	order := make([]string, 0, len(items))
	for _, row := range items {
		key := fmt.Sprintf("%d|%d", row.IDProduto, row.IDSubProduto)
		if _, ok := latest[key]; !ok {
			latest[key] = row
			order = append(order, key)
		}
	}

	var linhas []string
	usedBase := make(map[string]bool)
	stats := processStats{}

	// Processa itens do banco
	for _, key := range order {
		row := latest[key]

		// Preco efetivo: promocao vigente ou preco de varejo
		preco := parseNullFloat(row.ValPreco)
		promo := parseNullFloat(row.ValPromVarejo)
		ini := dateOnly(nullStringToString(row.DtIniPromoVar))
		fim := dateOnly(nullStringToString(row.DtFimPromoVar))
		if promo > 0 && ini != "" && fim != "" && hoje >= ini && hoje <= fim {
			preco = promo
		}

		// Item sem preco nao vai para a balanca (regra CISS: sufixo 00000)
		if preco <= 0 {
			stats.filtered++
			continue
		}

		bar, err := strconv.ParseInt(strings.TrimSpace(row.IDCodBarProd), 10, 64)
		if err != nil || bar <= 0 {
			stats.filtered++
			continue
		}

		// Codigo MGV: "01" + tipo(100=UN / 000=KG) + "00" + barra(4) + preco*10(5)
		tipo := "000"
		if strings.EqualFold(strings.TrimSpace(row.EmbalagemSaida), "UN") {
			tipo = "100"
		}
		base := fmt.Sprintf("01%s%04d", tipo, bar)
		code := fmt.Sprintf("%s%05d", base, int64(preco*10+1e-6))

		desc := strings.TrimSpace(row.DescrResProduto)
		if len(desc) > 40 {
			desc = desc[:40]
		}

		// Herda tabela de preco e flags do CISS/exportacao anterior quando o item ja existe
		priceCode := "9003"
		tail := padTail(defaultTail, 55)
		if ref, ok := cissByBase[base]; ok {
			priceCode = ref.PriceCode
			tail = padTail(ref.Tail, 55)
			usedBase[base] = true
			if ref.Code != code {
				stats.fixed++
			}
		}

		linhas = append(linhas, code+priceCode+padField(desc, 40)+tail)
		stats.kept++
	}

	// Adiciona itens do CISS que nao vieram do banco
	for base, ref := range cissByBase {
		if usedBase[base] {
			continue
		}
		linhas = append(linhas, ref.Code+ref.PriceCode+padField(ref.Desc, 40)+padTail(ref.Tail, 55))
		stats.added++
	}

	sort.Strings(linhas)
	return linhas, stats
}

// padField completa/trunca por bytes (formato ANSI do CISS)
func padField(s string, n int) string {
	if len(s) >= n {
		return s[:n]
	}
	return s + strings.Repeat(" ", n-len(s))
}

// padTail garante o campo final com exatamente n caracteres
func padTail(tail string, n int) string {
	tail = strings.TrimRight(tail, "\r\n")
	if len(tail) >= n {
		return tail[:n]
	}
	return tail + strings.Repeat("0", n-len(tail))
}

type matchResult struct {
	item  CissRefItem
	score int
}

func findBestMatch(desc string, candidates []CissRefItem) *matchResult {
	best := &matchResult{score: -1}
	descWords := strings.Fields(strings.ToUpper(desc))

	for _, c := range candidates {
		candWords := strings.Fields(strings.ToUpper(c.Desc))
		score := 0
		for _, dw := range descWords {
			for _, cw := range candWords {
				if dw == cw {
					score++
					break
				}
			}
		}
		if score > best.score {
			best.score = score
			best.item = c
		}
	}
	if best.score <= 0 {
		return nil
	}
	return best
}

func parseNullFloat(ns sql.NullString) float64 {
	if !ns.Valid {
		return 0
	}
	s := strings.ReplaceAll(strings.TrimSpace(ns.String), ",", ".")
	if s == "" {
		return 0
	}
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

func nullStringToString(ns sql.NullString) string {
	if !ns.Valid {
		return ""
	}
	return strings.TrimSpace(ns.String)
}

// dateOnly normaliza datas do banco ("2026-12-07T00:00:00-03:00") para "2026-12-07"
func dateOnly(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "T "); i >= 0 {
		s = s[:i]
	}
	return s
}

// writeITENSMGV escreve no formato CISS de 113 caracteres com CRLF
func writeITENSMGV(linhas []string, outputPath string) error {
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	f, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	conteudo := strings.Join(linhas, "\r\n") + "\r\n"
	_, err = f.WriteString(conteudo)
	return err
}