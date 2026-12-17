// Package api expõe os handlers HTTP (ver AGENTS.md §4.3).
package api

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/brunoavila55/tiiv_sheets/backend/internal/auth"
	"github.com/brunoavila55/tiiv_sheets/backend/internal/convert"
	"github.com/brunoavila55/tiiv_sheets/backend/internal/naming"
	"github.com/brunoavila55/tiiv_sheets/backend/internal/store"
)

const (
	maxUpload = 20 << 20
	maxFiles  = 20
)

type API struct {
	Store *store.Store
	Auth  *auth.Auth
	Loc   *time.Location
}

func (a *API) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/login", a.login)
	mux.HandleFunc("POST /api/logout", a.logout)
	mux.HandleFunc("GET /api/me", a.me)
	mux.HandleFunc("GET /healthz", a.health)

	p := func(pattern string, h http.HandlerFunc) { mux.Handle(pattern, a.Auth.Require(h)) }
	p("POST /api/convert", a.convert)
	p("GET /api/conversions", a.list)
	p("POST /api/conversions/import", a.importCSV)
	p("POST /api/conversions/new", a.newCSV)
	p("GET /api/conversions/zip", a.zip)
	p("GET /api/conversions/{id}", a.get)
	p("PUT /api/conversions/{id}", a.update)
	p("DELETE /api/conversions/{id}", a.delete)
	p("GET /api/conversions/{id}/download", a.download)
	mux.Handle("/api/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeErr(w, http.StatusNotFound, "rota não encontrada")
	}))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (a *API) internal(w http.ResponseWriter, err error) {
	log.Printf("erro interno: %v", err)
	writeErr(w, http.StatusInternalServerError, "erro interno, tente novamente")
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	if err := a.Store.Ping(r.Context()); err != nil {
		writeErr(w, http.StatusServiceUnavailable, "banco indisponível")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	if a.Auth.TooManyAttempts(r) {
		writeErr(w, http.StatusTooManyRequests, "muitas tentativas, aguarde 15 minutos")
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body)
	if !a.Auth.Login(w, r, body.Password) {
		writeErr(w, http.StatusUnauthorized, "senha incorreta")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	a.Auth.Logout(w)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	if !a.Auth.Authenticated(r) {
		writeErr(w, http.StatusUnauthorized, "faça login")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

type fileResult struct {
	SourceName string            `json:"source_name"`
	Error      string            `json:"error,omitempty"`
	Conversion *store.Conversion `json:"conversion,omitempty"`
	Preview    []convert.Row     `json:"preview,omitempty"`
}

func (a *API) convert(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
	if err := r.ParseMultipartForm(maxUpload); err != nil {
		writeErr(w, http.StatusBadRequest, "arquivo muito grande ou envio inválido (máx. 20 MB)")
		return
	}
	kind := r.FormValue("kind")
	if kind != "aniversario" && kind != "ativacao" {
		writeErr(w, http.StatusBadRequest, "escolha Aniversário ou Ativação")
		return
	}
	extra := convert.ParseExtra(r.FormValue("extra"))
	var forced time.Time
	if d := r.FormValue("date"); d != "" {
		t, err := time.Parse("2006-01-02", d)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "data inválida")
			return
		}
		forced = t
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		writeErr(w, http.StatusBadRequest, "envie pelo menos uma planilha")
		return
	}
	if len(files) > maxFiles {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("máximo de %d arquivos por vez", maxFiles))
		return
	}
	now := time.Now().In(a.Loc)
	out := []fileResult{}
	for _, fh := range files {
		res := fileResult{SourceName: filepath.Base(fh.Filename)}
		conv, err := a.convertOne(r, fh.Filename, func() ([]byte, error) {
			f, err := fh.Open()
			if err != nil {
				return nil, err
			}
			defer f.Close()
			return io.ReadAll(f)
		}, kind, extra, forced, now)
		if err != nil {
			res.Error = err.Error()
		} else {
			res.Conversion = conv.c
			res.Preview = conv.preview
		}
		out = append(out, res)
	}
	writeJSON(w, 200, map[string]any{"results": out})
}

type converted struct {
	c       *store.Conversion
	preview []convert.Row
}

func (a *API) convertOne(r *http.Request, name string, read func() ([]byte, error), kind string, extra convert.Extra, forced, now time.Time) (*converted, error) {
	data, err := read()
	if err != nil {
		return nil, errors.New("não foi possível ler o arquivo")
	}
	tbl, err := convert.ReadTable(name, data)
	if err != nil {
		return nil, err
	}
	res, err := convert.Convert(tbl, convert.Options{Extra: extra, Now: now})
	if err != nil {
		return nil, err
	}
	if len(res.Rows) == 0 {
		return nil, errors.New("nenhum contato válido encontrado na planilha")
	}
	ref := forced
	if ref.IsZero() {
		ref = res.ReferenceDate
	}
	if ref.IsZero() {
		ref = now
	}
	// Templates de aniversário e de satisfação (ativação) recebem o valor em "Parâmetro 1".
	rows := convert.AsParam(res.Rows)
	csvData := convert.WriteCSVParam(rows)
	c := &store.Conversion{
		Kind: kind, SourceName: filepath.Base(name), ReferenceDate: ref.Format("2006-01-02"),
		ExtraField: string(extra), RowCount: len(rows), Skipped: res.Skipped,
		CSV: string(csvData),
	}
	if err := a.Store.Create(r.Context(), c, naming.Base(kind, ref)); err != nil {
		log.Printf("salvar conversão: %v", err)
		return nil, errors.New("erro ao salvar a conversão")
	}
	prev := rows
	if len(prev) > 5 {
		prev = prev[:5]
	}
	return &converted{c: c, preview: prev}, nil
}

func (a *API) list(w http.ResponseWriter, r *http.Request) {
	list, err := a.Store.List(r.Context(), r.URL.Query().Get("q"), r.URL.Query().Get("kind"))
	if err != nil {
		a.internal(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": list})
}

func pathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

func (a *API) load(w http.ResponseWriter, r *http.Request) *store.Conversion {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "id inválido")
		return nil
	}
	c, err := a.Store.Get(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "arquivo não encontrado")
		return nil
	}
	if err != nil {
		a.internal(w, err)
		return nil
	}
	return c
}

func (a *API) get(w http.ResponseWriter, r *http.Request) {
	c := a.load(w, r)
	if c == nil {
		return
	}
	header, rows, err := convert.ParseOutputCSV([]byte(c.CSV))
	if err != nil {
		a.internal(w, err)
		return
	}
	if rows == nil {
		rows = [][]string{}
	}
	writeJSON(w, 200, map[string]any{"conversion": c, "header": header, "rows": rows})
}

func (a *API) update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "id inválido")
		return
	}
	var body struct {
		FileName *string    `json:"file_name"`
		Header   []string   `json:"header"`
		Rows     [][]string `json:"rows"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxUpload)).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	var name *string
	if body.FileName != nil {
		n := naming.Sanitize(*body.FileName) + ".csv"
		name = &n
	}
	var content *string
	count := 0
	if body.Rows != nil {
		header := body.Header
		if len(header) == 0 {
			header = convert.Header
		}
		clean := make([][]string, 0, len(body.Rows))
		for _, row := range body.Rows {
			empty := true
			for i := range row {
				row[i] = strings.TrimSpace(row[i])
				if row[i] != "" {
					empty = false
				}
			}
			if !empty {
				clean = append(clean, row)
			}
		}
		s := string(convert.WriteTable(header, clean))
		content, count = &s, len(clean)
	}
	c, err := a.Store.Update(r.Context(), id, name, content, count)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeErr(w, http.StatusNotFound, "arquivo não encontrado")
	case errors.Is(err, store.ErrNameTaken):
		writeErr(w, http.StatusConflict, err.Error())
	case err != nil:
		a.internal(w, err)
	default:
		writeJSON(w, 200, map[string]any{"conversion": c})
	}
}

func (a *API) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "id inválido")
		return
	}
	if err := a.Store.Delete(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "arquivo não encontrado")
			return
		}
		a.internal(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *API) download(w http.ResponseWriter, r *http.Request) {
	c := a.load(w, r)
	if c == nil {
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, c.FileName, url.PathEscape(c.FileName)))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, c.CSV)
}

// importCSV recebe um CSV qualquer para abrir no editor.
func (a *API) importCSV(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
	if err := r.ParseMultipartForm(maxUpload); err != nil {
		writeErr(w, http.StatusBadRequest, "arquivo muito grande ou envio inválido")
		return
	}
	f, fh, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "envie um arquivo CSV")
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "não foi possível ler o arquivo")
		return
	}
	header, rows, err := convert.ParseOutputCSV(data)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	now := time.Now().In(a.Loc)
	c := &store.Conversion{
		Kind: "avulso", SourceName: filepath.Base(fh.Filename), ReferenceDate: now.Format("2006-01-02"),
		ExtraField: "-", RowCount: len(rows), CSV: string(convert.WriteTable(header, rows)),
	}
	base := naming.Sanitize(fh.Filename)
	if err := a.Store.Create(r.Context(), c, base); err != nil {
		a.internal(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"conversion": c})
}

// zip baixa vários CSVs de uma vez (?ids=1,2,3).
func (a *API) zip(w http.ResponseWriter, r *http.Request) {
	var list []*store.Conversion
	for _, part := range strings.Split(r.URL.Query().Get("ids"), ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || id <= 0 {
			continue
		}
		c, err := a.Store.Get(r.Context(), id)
		if err != nil {
			continue
		}
		list = append(list, c)
		if len(list) >= 200 {
			break
		}
	}
	if len(list) == 0 {
		writeErr(w, http.StatusBadRequest, "nenhum arquivo selecionado")
		return
	}
	name := "NewLife_Lote_" + time.Now().In(a.Loc).Format("02-01-2006_15h04") + ".zip"
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	w.Header().Set("Cache-Control", "no-store")
	zw := zip.NewWriter(w)
	for _, c := range list {
		f, err := zw.CreateHeader(&zip.FileHeader{Name: c.FileName, Method: zip.Deflate, Modified: c.UpdatedAt})
		if err != nil {
			break
		}
		_, _ = io.WriteString(f, c.CSV)
	}
	_ = zw.Close()
}

// newCSV cria um CSV vazio (cabeçalho do chatbot) para preencher no editor.
func (a *API) newCSV(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body)
	now := time.Now().In(a.Loc)
	base := "NewLife_Lista_" + now.Format("02-01-2006")
	if strings.TrimSpace(body.Name) != "" {
		base = naming.Sanitize(body.Name)
	}
	c := &store.Conversion{
		Kind: "avulso", SourceName: "criado no editor", ReferenceDate: now.Format("2006-01-02"),
		ExtraField: "-", RowCount: 0, CSV: string(convert.WriteTable(convert.HeaderParam, nil)),
	}
	if err := a.Store.Create(r.Context(), c, base); err != nil {
		a.internal(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"conversion": c})
}
