package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// API JSON local: 200 em sucesso, 400 para entrada inválida, 404 para
// caminho desconhecido e 405 para método errado. Só escuta em 127.0.0.1.

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"erro": msg})
}

// NewHandler monta toda a superfície web (também usada pelos testes).
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/demo", handleDemo)
	mux.HandleFunc("/api/validate", handleValidate)
	return mux
}

func methodGuard(w http.ResponseWriter, r *http.Request, allowed string) bool {
	if r.Method != allowed {
		w.Header().Set("Allow", allowed)
		writeError(w, http.StatusMethodNotAllowed, "método "+r.Method+" não permitido aqui; use "+allowed)
		return false
	}
	return true
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		writeError(w, http.StatusNotFound, "página não encontrada: "+r.URL.Path)
		return
	}
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, indexHTML)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "servico": "ara417-molde", "versao": version,
		"endereco": "127.0.0.1:4170",
	})
}

func handleDemo(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	var schema, payloads any
	_ = json.Unmarshal([]byte(demoSchemaJSON), &schema)
	_ = json.Unmarshal([]byte(demoPayloadsJSON), &payloads)
	writeJSON(w, http.StatusOK, map[string]any{
		"schema": schema, "payloads": payloads, "relatorio": DemoReport(),
	})
}

type validateRequest struct {
	Schema   json.RawMessage `json:"schema"`
	Payload  json.RawMessage `json:"payload"`
	Payloads json.RawMessage `json:"payloads"`
}

func handleValidate(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodPost) {
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "não consegui ler o corpo da requisição")
		return
	}
	var req validateRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "corpo não é JSON válido: "+err.Error())
		return
	}
	if len(req.Schema) == 0 {
		writeError(w, http.StatusBadRequest, "campo \"schema\" é obrigatório")
		return
	}
	schema, err := ParseSchema(req.Schema)
	if err != nil {
		writeError(w, http.StatusBadRequest, "schema recusado: "+err.Error())
		return
	}
	var payloads []any
	switch {
	case len(req.Payloads) > 0:
		if err := json.Unmarshal(req.Payloads, &payloads); err != nil {
			writeError(w, http.StatusBadRequest, "\"payloads\" precisa ser uma lista de payloads JSON")
			return
		}
	case len(req.Payload) > 0:
		var single any
		if err := json.Unmarshal(req.Payload, &single); err != nil {
			writeError(w, http.StatusBadRequest, "\"payload\" não é JSON válido")
			return
		}
		payloads = []any{single}
	default:
		writeError(w, http.StatusBadRequest, "informe \"payload\" (um) ou \"payloads\" (lista)")
		return
	}
	writeJSON(w, http.StatusOK, Analyze(schema, payloads))
}

// Serve sobe a oficina apenas em 127.0.0.1 — nunca na rede.
func Serve(port int) error {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	fmt.Printf("ARA 417 — Molde em http://%s (só nesta máquina; Ctrl+C para parar)\n", addr)
	return http.ListenAndServe(addr, NewHandler())
}
