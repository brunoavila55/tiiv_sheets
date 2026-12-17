package convert

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

// sampleXLSX monta uma planilha no mesmo layout do relatório do ERP (dados fictícios).
func sampleXLSX(t *testing.T) []byte {
	t.Helper()
	f := excelize.NewFile()
	s := f.GetSheetName(0)
	f.SetSheetName(s, "Data")
	rows := [][]any{
		{"Cód Cliente", "Cliente", "CPF/CNPJ", "Tipo Cliente", "Celular", "Adesão", "Ativação", "Status Contrato", "Presvisão_vencimento", "Plano", "Fone Residencial", "Email", "Dia", "Mês", "Cidade", "Empresa"},
		{nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, 16, 12},
		{1, "FULANO GONÇALVES", "000.000.000-00", "Física", 54997064089, "19/07/2022", "19/07/2022", "Ativo", "", "PLANO", 5493276452, "", 16, 12, "Passo Fundo", "X"},
		{2, "MARIA DA SILVA (PONTO 2)", "", "Física", 53997060159, "30/09/2024", "30/09/2024", "Suspenso", "", "", nil, nil, 16, 12, "Bagé", "X"},
		{3, "MARIA DA SILVA", "", "Física", 53997060159, "30/09/2020", "17/12/2020", "Ativo", "", "", nil, nil, 16, 12, "Bagé", "X"},
		{4, "SEM CELULAR", "", "Física", nil, "", "", "Ativo", "", "", 5432321512, nil, 16, 12, "", ""},
		{5, "SO FIXO VIRA CEL", "", "Física", nil, "", "", "Ativo", "", "", 54991630712, nil, 16, 12, "", ""},
		{6, "JECE JAMES DA ROCHA'", "", "Física", "(11) 95460-4505", "06/10/2026", "06/10/2026", "Ativo", "", "", nil, nil, 16, 12, "", ""},
		{"Qtd: 6"},
	}
	for i, r := range rows {
		cellName, _ := excelize.CoordinatesToCellName(1, i+1)
		if err := f.SetSheetRow("Data", cellName, &r); err != nil {
			t.Fatal(err)
		}
	}
	var b bytes.Buffer
	if err := f.Write(&b); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestConvertXLSX(t *testing.T) {
	tbl, err := ReadTable("base.xlsx", sampleXLSX(t))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	res, err := Convert(tbl, Options{Extra: ExtraFirstName, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	want := []Row{
		{Phone: "5554997064089", Extra: "Fulano"},
		{Phone: "5553997060159", Extra: "Maria"},
		{Phone: "5554991630712", Extra: "So"},
		{Phone: "5511954604505", Extra: "Jece"},
	}
	if len(res.Rows) != len(want) {
		t.Fatalf("rows = %+v", res.Rows)
	}
	for i := range want {
		if res.Rows[i] != want[i] {
			t.Errorf("row %d = %+v, want %+v", i, res.Rows[i], want[i])
		}
	}
	if len(res.Skipped) != 2 {
		t.Errorf("skipped = %+v", res.Skipped)
	}
	if got := res.ReferenceDate.Format("02/01/2006"); got != "16/12/2026" {
		t.Errorf("ref date = %s", got)
	}

	years, _ := Convert(tbl, Options{Extra: ExtraYears, Now: now})
	if years.Rows[0].Extra != "4" || years.Rows[1].Extra != "2" {
		t.Errorf("anos = %+v", years.Rows)
	}
}

func TestOutputMatchesModel(t *testing.T) {
	model, err := os.ReadFile("testdata/model.csv")
	if err != nil {
		t.Fatal(err)
	}
	out := WriteCSV(nil)
	if !bytes.Equal(out, model) {
		t.Fatalf("cabeçalho difere do model.csv:\n%q\n%q", out, model)
	}
	got := string(WriteCSV([]Row{{Phone: "5554997064089", Extra: "Alisson"}}))
	if got != "Número de telefone;Dados extras\r\n5554997064089;Alisson\r\n" {
		t.Fatalf("got %q", got)
	}
}

func TestNormalizePhone(t *testing.T) {
	cases := map[string]string{
		"54997064089":         "5554997064089",
		"5554997064089":       "5554997064089",
		"+55 (54) 99706-4089": "5554997064089",
		"054997064089":        "5554997064089",
		"5499706408":          "5554999706408",
		"5.4997064089E10":     "5554997064089",
	}
	for in, want := range cases {
		got, err := NormalizePhone(in)
		if err != nil || got != want {
			t.Errorf("%q → %q, %v (want %q)", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "5432321512", "123", "5554327"} {
		if _, err := NormalizePhone(bad); err == nil {
			t.Errorf("%q deveria ser inválido", bad)
		}
	}
}

func TestCleanName(t *testing.T) {
	cases := map[string]string{
		"CARLOS PATRIQUE DA LUZ NUNES (FRANCISICO HERMENEGILDO, 829)": "Carlos Patrique da Luz Nunes",
		"DANIEL GONÇALVES SILVEIRA 2":                                 "Daniel Gonçalves Silveira",
		"RENATA GABRIELA SCHRODER ( PONTO 2 )":                        "Renata Gabriela Schroder",
		"MARCUS BENTO  RIVAS ARESÇO-GENERAL MALLET":                   "Marcus Bento Rivas Aresço-General Mallet",
	}
	for in, want := range cases {
		if got := CleanName(in); got != want {
			t.Errorf("%q → %q (want %q)", in, got, want)
		}
	}
}

func TestReadCSVLatin1(t *testing.T) {
	data := []byte("Cliente,Celular\nJos\xe9,54997064089\n")
	tbl, err := ReadCSV(data)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Convert(tbl, Options{})
	if err != nil || len(res.Rows) != 1 || res.Rows[0].Extra != "José" {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestParamOutput(t *testing.T) {
	got := string(WriteCSVParam(AsParam([]Row{{Phone: "5555999572116", Extra: "Bruno"}})))
	want := "Número de telefone;Dados extras;Parâmetro 1\r\n5555999572116;;Bruno\r\n"
	if got != want {
		t.Fatalf("got %q", got)
	}
}
