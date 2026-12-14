package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func mustSchema(t *testing.T, s string) *Schema {
	t.Helper()
	sch, err := ParseSchema([]byte(s))
	if err != nil {
		t.Fatalf("ParseSchema(%s): %v", s, err)
	}
	return sch
}

func mustJSON(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// ---- valores-âncora do exemplo embutido ----

func TestDemoAnchors(t *testing.T) {
	rep := DemoReport()
	if rep.Total != 4 || rep.Valid != 2 || rep.Invalid != 2 {
		t.Fatalf("total/válidos/inválidos = %d/%d/%d, esperado 4/2/2", rep.Total, rep.Valid, rep.Invalid)
	}
	if rep.TotalViolations != 7 {
		t.Fatalf("violações = %d, esperado 7", rep.TotalViolations)
	}
	wantPerPiece := []int{0, 5, 2, 0}
	for i, r := range rep.Results {
		if len(r.Violations) != wantPerPiece[i] {
			t.Errorf("peça %d: %d violações, esperado %d (%v)", i+1, len(r.Violations), wantPerPiece[i], r.Violations)
		}
	}
	if rep.Coverage.FieldsTotal != 12 || rep.Coverage.FieldsExercised != 11 || rep.Coverage.Percent != 91.7 {
		t.Fatalf("cobertura = %+v, esperado 11/12 = 91,7%%", rep.Coverage)
	}
	if len(rep.Drift.NewFields) != 1 || rep.Drift.NewFields[0].Path != "$.desconto" || rep.Drift.NewFields[0].Count != 1 {
		t.Fatalf("campos novos = %+v, esperado $.desconto ×1", rep.Drift.NewFields)
	}
	if len(rep.Drift.NeverExercised) != 1 || rep.Drift.NeverExercised[0] != "$.observacao" {
		t.Fatalf("nunca exercitados = %v, esperado [$.observacao]", rep.Drift.NeverExercised)
	}
	if len(rep.Drift.TypeChanges) != 1 || rep.Drift.TypeChanges[0].Path != "$.itens[].qtd" ||
		rep.Drift.TypeChanges[0].SchemaType != "integer" {
		t.Fatalf("tipos mudados = %+v, esperado $.itens[].qtd integer", rep.Drift.TypeChanges)
	}
	missing := map[string]int{}
	for _, f := range rep.Drift.MissingRequired {
		missing[f.Path] = f.Count
	}
	if missing["$.cliente.email"] != 1 || missing["$.total"] != 1 || len(missing) != 2 {
		t.Fatalf("obrigatórios ausentes = %v", missing)
	}
}

func TestDemoViolationPaths(t *testing.T) {
	rep := DemoReport()
	var paths []string
	for _, v := range rep.Results[1].Violations {
		paths = append(paths, v.Path+":"+v.Rule)
	}
	want := "$.cliente.email:format,$.desconto:additionalProperties,$.id:format,$.itens[0].qtd:type,$.status:enum"
	if strings.Join(paths, ",") != want {
		t.Fatalf("peça 2 = %v, esperado %s", paths, want)
	}
}

// ---- núcleo: subconjunto de schema ----

func TestParseSchemaRejectsUnsupported(t *testing.T) {
	for _, s := range []string{
		`{"$ref": "#/defs/x"}`,
		`{"type": "object", "allOf": []}`,
		`{"type": "texto"}`,
		`{"type": "string", "format": "telefone"}`,
		`{"type": "string", "pattern": "^a"}`,
		`não é json`,
		`[1,2]`,
		`{"required": "nome"}`,
		`{"enum": []}`,
		`{"additionalProperties": "não"}`,
	} {
		if _, err := ParseSchema([]byte(s)); err == nil {
			t.Errorf("schema deveria ser recusado: %s", s)
		}
	}
}

func TestValidateRules(t *testing.T) {
	cases := []struct {
		name, schema, payload, wantRule, wantPath string
	}{
		{"tipo", `{"type":"integer"}`, `"três"`, "type", "$"},
		{"inteiro fracionário", `{"type":"integer"}`, `2.5`, "type", "$"},
		{"obrigatório", `{"type":"object","required":["nome"]}`, `{}`, "required", "$.nome"},
		{"enum", `{"enum":["a","b"]}`, `"c"`, "enum", "$"},
		{"email", `{"type":"string","format":"email"}`, `"sem-arroba"`, "format", "$"},
		{"data", `{"type":"string","format":"date"}`, `"2026-13-40"`, "format", "$"},
		{"data-hora", `{"type":"string","format":"date-time"}`, `"amanhã"`, "format", "$"},
		{"uuid", `{"type":"string","format":"uuid"}`, `"abc"`, "format", "$"},
		{"uri", `{"type":"string","format":"uri"}`, `"não é uri"`, "format", "$"},
		{"extra proibido", `{"type":"object","additionalProperties":false,"properties":{"a":{"type":"integer"}}}`,
			`{"a":1,"b":2}`, "additionalProperties", "$.b"},
		{"extra com schema", `{"type":"object","additionalProperties":{"type":"integer"}}`,
			`{"a":"texto"}`, "type", "$.a"},
		{"item de lista", `{"type":"array","items":{"type":"integer"}}`, `[1,"dois",3]`, "type", "$[1]"},
		{"aninhado", `{"type":"object","properties":{"c":{"type":"object","required":["email"]}}}`,
			`{"c":{}}`, "required", "$.c.email"},
	}
	for _, c := range cases {
		vs := Validate(mustSchema(t, c.schema), mustJSON(t, c.payload))
		if len(vs) != 1 || vs[0].Rule != c.wantRule || vs[0].Path != c.wantPath {
			t.Errorf("%s: violações = %+v, esperado 1× %s em %s", c.name, vs, c.wantRule, c.wantPath)
		}
	}
}

func TestValidateAccepts(t *testing.T) {
	cases := []struct{ schema, payload string }{
		{`{"type":"number"}`, `3`}, // inteiro cabe em number
		{`{"type":"integer"}`, `3`},
		{`{"type":"string","format":"email"}`, `"a@b.com.br"`},
		{`{"type":"string","format":"date"}`, `"2026-12-14"`},
		{`{"type":"string","format":"date-time"}`, `"2026-12-14T16:30:00-03:00"`},
		{`{"type":"string","format":"uuid"}`, `"3f6b2a90-1c4d-4e8a-9b2f-0a1b2c3d4e5f"`},
		{`{"type":"string","format":"uri"}`, `"https://exemplo.com.br/pagina"`},
		{`{"type":"object","additionalProperties":true}`, `{"qualquer":1}`},
		{`{"type":"object"}`, `{"extra":"permitido por padrão"}`},
		{`{"enum":[1,"dois",true,null]}`, `null`},
		{`{"type":"array","items":{"type":"string"}}`, `[]`},
		{`{}`, `{"sem":"molde"}`},
	}
	for _, c := range cases {
		if vs := Validate(mustSchema(t, c.schema), mustJSON(t, c.payload)); len(vs) != 0 {
			t.Errorf("%s × %s deveria aprovar, violações: %+v", c.schema, c.payload, vs)
		}
	}
}

// ---- drift e cobertura ----

func TestDriftAndCoverage(t *testing.T) {
	sch := mustSchema(t, `{"type":"object","required":["a"],"properties":{
		"a":{"type":"integer"},"b":{"type":"string"},"c":{"type":"boolean"}}}`)
	payloads := []any{
		mustJSON(t, `{"a":1,"b":"x","extra":{"sub":1}}`),
		mustJSON(t, `{"b":"y","a":"um"}`),
	}
	rep := Analyze(sch, payloads)
	if rep.Coverage.FieldsTotal != 3 || rep.Coverage.FieldsExercised != 2 {
		t.Fatalf("cobertura = %+v, esperado 2/3", rep.Coverage)
	}
	if len(rep.Drift.NewFields) != 1 || rep.Drift.NewFields[0].Path != "$.extra" {
		t.Fatalf("campo novo deveria ser só $.extra (topo), veio %+v", rep.Drift.NewFields)
	}
	if len(rep.Drift.TypeChanges) != 1 || rep.Drift.TypeChanges[0].Path != "$.a" {
		t.Fatalf("tipo mudado = %+v", rep.Drift.TypeChanges)
	}
	if len(rep.Drift.NeverExercised) != 1 || rep.Drift.NeverExercised[0] != "$.c" {
		t.Fatalf("nunca exercitado = %v", rep.Drift.NeverExercised)
	}
}

func TestAnalyzeEmptyBatch(t *testing.T) {
	rep := Analyze(DemoSchema(), nil)
	if rep.Total != 0 || rep.Coverage.FieldsExercised != 0 || rep.Coverage.Percent != 0 {
		t.Fatalf("lote vazio = %+v", rep)
	}
	if rep.Results == nil || rep.Drift.NewFields == nil {
		t.Fatal("listas devem vir vazias, não nulas (JSON estável)")
	}
}

// ---- API ----

func doReq(t *testing.T, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, path, nil)
	} else {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
	}
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, r)
	return rec
}

func TestAPI(t *testing.T) {
	if rec := doReq(t, "GET", "/api/health", ""); rec.Code != 200 {
		t.Fatalf("health = %d", rec.Code)
	}
	rec := doReq(t, "GET", "/api/demo", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"total_violacoes":7`) {
		t.Fatalf("demo = %d %s", rec.Code, rec.Body.String())
	}
	rec = doReq(t, "POST", "/api/validate",
		`{"schema":{"type":"object","required":["nome"]},"payload":{}}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"caminho":"$.nome"`) {
		t.Fatalf("validate = %d %s", rec.Code, rec.Body.String())
	}
	rec = doReq(t, "POST", "/api/validate",
		`{"schema":{"type":"integer"},"payloads":[1,"dois"]}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"validos":1`) {
		t.Fatalf("validate lista = %d %s", rec.Code, rec.Body.String())
	}
	for _, bad := range []string{
		`não json`,
		`{"payload":{}}`,
		`{"schema":{"$ref":"x"},"payload":{}}`,
		`{"schema":{"type":"integer"}}`,
		`{"schema":{"type":"integer"},"payloads":{"não":"lista"}}`,
	} {
		if rec := doReq(t, "POST", "/api/validate", bad); rec.Code != 400 {
			t.Errorf("validate %q = %d, esperado 400", bad, rec.Code)
		}
	}
	if rec := doReq(t, "GET", "/nada", ""); rec.Code != 404 {
		t.Errorf("404 esperado, veio %d", rec.Code)
	}
	if rec := doReq(t, "GET", "/api/validate", ""); rec.Code != 405 {
		t.Errorf("405 esperado, veio %d", rec.Code)
	}
	if rec := doReq(t, "POST", "/api/demo", ""); rec.Code != 405 {
		t.Errorf("405 esperado, veio %d", rec.Code)
	}
	rec = doReq(t, "GET", "/", "")
	if rec.Code != 200 {
		t.Fatalf("index = %d", rec.Code)
	}
	page := rec.Body.String()
	for _, want := range []string{"ARA 417 — Molde", "A peça só sai se couber no molde",
		"APROVADO", "REPROVADO", "Ficha de inspeção", "paquímetro"} {
		if !strings.Contains(page, want) {
			t.Errorf("página sem %q", want)
		}
	}
	for _, banned := range []string{"http://cdn", "https://cdn", "googleapis", "unpkg", "jsdelivr"} {
		if strings.Contains(page, banned) {
			t.Errorf("página com CDN proibido: %s", banned)
		}
	}
}

// ---- gráfico byte a byte ----

func TestChartMatchesAsset(t *testing.T) {
	asset, err := os.ReadFile("assets/grafico.svg")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(asset, []byte(ChartSVG())) {
		t.Fatal("assets/grafico.svg difere do gerado pelo código; rode: make grafico")
	}
	if ChartSVG() != ChartSVG() {
		t.Fatal("gráfico não é determinístico")
	}
}

// ---- CLI scan em arquivos temporários ----

func TestScanFiles(t *testing.T) {
	dir := t.TempDir()
	schema := dir + "/schema.json"
	good := dir + "/bom.json"
	bad := dir + "/ruim.json"
	_ = os.WriteFile(schema, []byte(`{"type":"object","required":["nome"]}`), 0o644)
	_ = os.WriteFile(good, []byte(`[{"nome":"a"},{"nome":"b"}]`), 0o644)
	_ = os.WriteFile(bad, []byte(`{}`), 0o644)
	if code := run([]string{"scan", schema, good}); code != 0 {
		t.Errorf("scan aprovado = %d, esperado 0", code)
	}
	if code := run([]string{"scan", schema, bad}); code != 1 {
		t.Errorf("scan reprovado = %d, esperado 1", code)
	}
	if code := run([]string{"scan", schema}); code != 2 {
		t.Errorf("scan sem payload = %d, esperado 2", code)
	}
	if code := run([]string{"scan", dir + "/sumiu.json", good}); code != 2 {
		t.Errorf("scan arquivo ausente = %d, esperado 2", code)
	}
	if code := run([]string{"help"}); code != 0 {
		t.Errorf("help = %d", code)
	}
	if code := run([]string{"demo"}); code != 0 {
		t.Errorf("demo = %d", code)
	}
	if code := run([]string{"desconhecido"}); code != 2 {
		t.Errorf("comando desconhecido = %d", code)
	}
}
