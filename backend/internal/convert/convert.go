// Package convert transforma a planilha "base" do ERP (aniversários / ativações)
// no CSV aceito pelo chatbot oficial da Meta ("Número de telefone;Dados extras").
package convert

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Header é o cabeçalho exato do model.csv.
var Header = []string{"Número de telefone", "Dados extras"}

// HeaderParam é o cabeçalho dos templates com variável ({{customer_name}}), ex.: aniversário.
var HeaderParam = []string{"Número de telefone", "Dados extras", "Parâmetro 1"}

// Extra define o que vai para a coluna "Dados extras".
type Extra string

const (
	ExtraFirstName Extra = "primeiro_nome"
	ExtraFullName  Extra = "nome_completo"
	ExtraYears     Extra = "anos_cliente"
	ExtraEmpty     Extra = "vazio"
)

func ParseExtra(s string) Extra {
	switch Extra(s) {
	case ExtraFullName, ExtraYears, ExtraEmpty:
		return Extra(s)
	}
	return ExtraFirstName
}

// Row é uma linha de saída.
type Row struct {
	Phone string `json:"phone"`
	Extra string `json:"extra"`
	Param string `json:"param,omitempty"`
}

// Skipped descreve uma linha ignorada.
type Skipped struct {
	Line   int    `json:"line"`
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// Result é o resultado de uma conversão.
type Result struct {
	Rows          []Row
	Skipped       []Skipped
	ReferenceDate time.Time // zero se a planilha não informa Dia/Mês
}

// ReadTable lê .xlsx ou .csv e devolve as linhas como texto.
func ReadTable(filename string, data []byte) ([][]string, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".xlsx", ".xlsm", ".xltx":
		f, err := excelize.OpenReader(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("não foi possível abrir a planilha: %w", err)
		}
		defer f.Close()
		sheets := f.GetSheetList()
		if len(sheets) == 0 {
			return nil, errors.New("a planilha não tem abas")
		}
		// usa a primeira aba que tenha cabeçalho reconhecível
		for _, s := range sheets {
			rows, err := f.GetRows(s)
			if err != nil {
				continue
			}
			if findHeader(rows) >= 0 {
				return rows, nil
			}
		}
		return f.GetRows(sheets[0])
	case ".csv", ".txt":
		return ReadCSV(data)
	case ".xls":
		return nil, errors.New("formato .xls antigo não suportado: salve como .xlsx no Excel e envie novamente")
	}
	return nil, fmt.Errorf("formato %q não suportado (use .xlsx ou .csv)", ext)
}

// ReadCSV lê CSV com separador ; ou , (detectado), UTF-8 com/sem BOM ou Latin-1.
func ReadCSV(data []byte) ([][]string, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(data) {
		dec, _, err := transform.Bytes(charmap.Windows1252.NewDecoder(), data)
		if err == nil {
			data = dec
		}
	}
	firstLine := data
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		firstLine = data[:i]
	}
	sep := ';'
	if bytes.Count(firstLine, []byte{','}) > bytes.Count(firstLine, []byte{';'}) {
		sep = ','
	}
	r := csv.NewReader(bytes.NewReader(data))
	r.Comma = sep
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	var out [][]string
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("CSV inválido: %w", err)
		}
		out = append(out, rec)
	}
	return out, nil
}

// Key normaliza um texto de cabeçalho: sem acentos, minúsculo, só letras/dígitos.
func Key(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	r, _, _ := transform.String(t, s)
	r = strings.ToLower(r)
	var b strings.Builder
	for _, c := range r {
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			b.WriteRune(c)
		}
	}
	return b.String()
}

var (
	phoneKeys  = []string{"celular", "telefonecelular", "fonecelular", "whatsapp", "numerodetelefone", "telefone", "fone"}
	altKeys    = []string{"foneresidencial", "telefoneresidencial", "fonecomercial"}
	nameKeys   = []string{"cliente", "nome", "nomecliente", "razaosocial", "dadosextras"}
	dayKeys    = []string{"dia"}
	monthKeys  = []string{"mes"}
	activKeys  = []string{"ativacao", "dataativacao", "adesao", "datainstalacao", "instalacao"}
	statusKeys = []string{"statuscontrato", "status"}
)

type cols struct{ phone, alt, name, day, month, activ, status int }

func findCol(h []string, keys []string) int {
	for _, k := range keys {
		for i, c := range h {
			if Key(c) == k {
				return i
			}
		}
	}
	return -1
}

func findHeader(rows [][]string) int {
	for i, r := range rows {
		if i > 30 {
			break
		}
		if findCol(r, phoneKeys) >= 0 {
			return i
		}
	}
	return -1
}

var (
	reNonDigit = regexp.MustCompile(`\D`)
	reParen    = regexp.MustCompile(`\([^)]*\)?`)
	reJunk     = regexp.MustCompile(`[^\p{L}\s'-]`)
	reSpaces   = regexp.MustCompile(`\s+`)
)

// NormalizePhone devolve o telefone no formato 55DDDNNNNNNNNN ou erro.
func NormalizePhone(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	// valores numéricos do Excel podem vir como "5.49970640E10"
	if strings.ContainsAny(raw, "eE") {
		if f, err := strconv.ParseFloat(raw, 64); err == nil {
			raw = strconv.FormatFloat(f, 'f', 0, 64)
		}
	}
	d := reNonDigit.ReplaceAllString(raw, "")
	d = strings.TrimLeft(d, "0")
	if d == "" {
		return "", errors.New("sem telefone")
	}
	if (len(d) == 12 || len(d) == 13) && strings.HasPrefix(d, "55") {
		d = d[2:]
	}
	switch len(d) {
	case 11:
		if d[2] != '9' {
			return "", errors.New("telefone inválido")
		}
	case 10:
		if d[2] < '6' {
			return "", errors.New("telefone fixo (não recebe WhatsApp)")
		}
		d = d[:2] + "9" + d[2:]
	default:
		return "", errors.New("telefone com quantidade de dígitos inválida")
	}
	if d[0] == '0' || d[1] == '0' {
		return "", errors.New("DDD inválido")
	}
	return "55" + d, nil
}

// IsValidPhone diz se o telefone já está no formato final.
func IsValidPhone(p string) bool {
	if len(p) != 13 || !strings.HasPrefix(p, "55") {
		return false
	}
	for _, c := range p {
		if c < '0' || c > '9' {
			return false
		}
	}
	return p[4] == '9'
}

var lowerWords = map[string]bool{"da": true, "de": true, "do": true, "das": true, "dos": true, "e": true, "di": true, "du": true}

// CleanName limpa e capitaliza um nome ("JOAO DA SILVA (PONTO 2)" → "Joao da Silva").
func CleanName(raw string) string {
	s := reParen.ReplaceAllString(raw, " ")
	s = reJunk.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, "'", " ")
	s = strings.TrimSpace(reSpaces.ReplaceAllString(s, " "))
	parts := strings.Fields(strings.ToLower(s))
	for i, p := range parts {
		if i > 0 && lowerWords[p] {
			continue
		}
		// capitaliza também após hífen
		sub := strings.Split(p, "-")
		for j, w := range sub {
			r, n := utf8.DecodeRuneInString(w)
			if n > 0 {
				sub[j] = string(unicode.ToUpper(r)) + w[n:]
			}
		}
		parts[i] = strings.Join(sub, "-")
	}
	return strings.Join(parts, " ")
}

// FirstName devolve o primeiro nome já limpo.
func FirstName(raw string) string {
	n := CleanName(raw)
	if i := strings.IndexAny(n, " -"); i > 0 {
		return n[:i]
	}
	return n
}

func cell(r []string, i int) string {
	if i < 0 || i >= len(r) {
		return ""
	}
	return strings.TrimSpace(r[i])
}

func parseBRDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"02/01/2006", "2/1/2006", "2006-01-02", "01-02-06", "02/01/06"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	// número serial do Excel
	if f, err := strconv.ParseFloat(s, 64); err == nil && f > 20000 && f < 80000 {
		return time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(f)), true
	}
	return time.Time{}, false
}

// Options controla a conversão.
type Options struct {
	Extra Extra
	Now   time.Time // data "hoje" (fuso de São Paulo), usada para o ano e anos de cliente
}

// Convert aplica as regras do AGENTS.md §3.
func Convert(rows [][]string, opt Options) (*Result, error) {
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	hi := findHeader(rows)
	if hi < 0 {
		return nil, errors.New("não encontrei a coluna de celular/telefone no cabeçalho da planilha")
	}
	h := rows[hi]
	c := cols{
		phone: findCol(h, phoneKeys), alt: findCol(h, altKeys), name: findCol(h, nameKeys),
		day: findCol(h, dayKeys), month: findCol(h, monthKeys), activ: findCol(h, activKeys),
		status: findCol(h, statusKeys),
	}
	res := &Result{}
	// pré-passagem: data de referência (Dia/Mês) — usada também para "anos de cliente"
	for i := hi + 1; i < len(rows) && res.ReferenceDate.IsZero(); i++ {
		d, err1 := strconv.Atoi(cell(rows[i], c.day))
		m, err2 := strconv.Atoi(cell(rows[i], c.month))
		if err1 == nil && err2 == nil && d >= 1 && d <= 31 && m >= 1 && m <= 12 {
			res.ReferenceDate = time.Date(opt.Now.Year(), time.Month(m), d, 0, 0, 0, 0, time.UTC)
		}
	}
	ageAt := opt.Now
	if !res.ReferenceDate.IsZero() {
		ageAt = res.ReferenceDate
	}
	seen := map[string]bool{}
	for i := hi + 1; i < len(rows); i++ {
		r := rows[i]
		line := i + 1
		name := cell(r, c.name)
		phoneRaw := cell(r, c.phone)
		altRaw := cell(r, c.alt)

		if name == "" && phoneRaw == "" && altRaw == "" {
			continue // linha vazia / linha-resumo com só Dia e Mês
		}
		joined := strings.ToLower(strings.Join(r, " "))
		if strings.HasPrefix(strings.TrimSpace(joined), "qtd") || strings.HasPrefix(strings.TrimSpace(joined), "total") {
			continue
		}
		phone, err := NormalizePhone(phoneRaw)
		if err != nil && altRaw != "" {
			if p2, err2 := NormalizePhone(altRaw); err2 == nil {
				phone, err = p2, nil
			}
		}
		display := CleanName(name)
		if err != nil {
			res.Skipped = append(res.Skipped, Skipped{Line: line, Name: display, Reason: err.Error()})
			continue
		}
		if seen[phone] {
			res.Skipped = append(res.Skipped, Skipped{Line: line, Name: display, Reason: "telefone repetido (já incluído)"})
			continue
		}
		seen[phone] = true

		var extra string
		switch opt.Extra {
		case ExtraFullName:
			extra = display
		case ExtraYears:
			if t, ok := parseBRDate(cell(r, c.activ)); ok {
				y := ageAt.Year() - t.Year()
				if ageAt.Month() < t.Month() || (ageAt.Month() == t.Month() && ageAt.Day() < t.Day()) {
					y-- // ainda não completou no ano corrente
				}
				if y < 0 {
					y = 0
				}
				extra = strconv.Itoa(y)
			}
		case ExtraEmpty:
			extra = ""
		default:
			extra = FirstName(name)
		}
		res.Rows = append(res.Rows, Row{Phone: phone, Extra: extra})
	}
	return res, nil
}

// WriteCSV gera o CSV final no formato exato do model.csv (; + CRLF, UTF-8 sem BOM).
func WriteCSV(rows []Row) []byte {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	w.Comma = ';'
	w.UseCRLF = true
	_ = w.Write(Header)
	for _, r := range rows {
		_ = w.Write([]string{strings.TrimSpace(r.Phone), strings.TrimSpace(r.Extra)})
	}
	w.Flush()
	return b.Bytes()
}

// AsParam move o valor de "Dados extras" para "Parâmetro 1" (variável do template).
func AsParam(rows []Row) []Row {
	out := make([]Row, len(rows))
	for i, r := range rows {
		out[i] = Row{Phone: r.Phone, Param: r.Extra}
	}
	return out
}

// WriteCSVParam gera "Número de telefone;Dados extras;Parâmetro 1" (Dados extras vazio).
func WriteCSVParam(rows []Row) []byte {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	w.Comma = ';'
	w.UseCRLF = true
	_ = w.Write(HeaderParam)
	for _, r := range rows {
		_ = w.Write([]string{strings.TrimSpace(r.Phone), strings.TrimSpace(r.Extra), strings.TrimSpace(r.Param)})
	}
	w.Flush()
	return b.Bytes()
}

// ParseOutputCSV lê um CSV (gerado ou avulso) para o editor: devolve cabeçalho e linhas.
func ParseOutputCSV(data []byte) ([]string, [][]string, error) {
	rows, err := ReadCSV(data)
	if err != nil {
		return nil, nil, err
	}
	if len(rows) == 0 {
		return append([]string(nil), Header...), nil, nil
	}
	return rows[0], rows[1:], nil
}

// WriteTable escreve cabeçalho + linhas arbitrárias com ; e CRLF.
func WriteTable(header []string, rows [][]string) []byte {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	w.Comma = ';'
	w.UseCRLF = true
	_ = w.Write(header)
	for _, r := range rows {
		_ = w.Write(r)
	}
	w.Flush()
	return b.Bytes()
}
