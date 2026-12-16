package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, PaginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, map[string]any{"ok": true, "agente": "ara792", "versao": versao, "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, Demo())
	})
	mux.HandleFunc("/api/gerar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var corpo struct {
			Spec      Spec   `json:"spec"`
			Linguagem string `json:"linguagem"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&corpo); err != nil {
			http.Error(w, "JSON inválido: {\"spec\": {...}, \"linguagem\": \"go|ts|py|todos\"}", http.StatusBadRequest)
			return
		}
		v := Validar(corpo.Spec)
		resp := map[string]any{"validacao": v, "metricas": corpo.Spec.Metricas()}
		if v.Valida {
			ling := corpo.Linguagem
			if ling == "" {
				ling = "todos"
			}
			if ling == "todos" {
				resp["codigos"] = map[string]string{
					"go": GerarGo(corpo.Spec), "ts": GerarTS(corpo.Spec), "py": GerarPy(corpo.Spec),
				}
			} else if codigo, err := Gerar(corpo.Spec, ling); err == nil {
				resp["codigos"] = map[string]string{ling: codigo}
			} else {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		jsonOut(w, resp)
	})
	mux.HandleFunc("/api/diff", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var corpo struct {
			Antes  Spec `json:"antes"`
			Depois Spec `json:"depois"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&corpo); err != nil {
			http.Error(w, "JSON inválido: {\"antes\": {...}, \"depois\": {...}}", http.StatusBadRequest)
			return
		}
		jsonOut(w, CompararSpecs(corpo.Antes, corpo.Depois))
	})
	return mux
}

func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func Servir() error {
	fmt.Printf("ARA 792 SDK Generator (fábrica de chaves) em http://127.0.0.1:%d (só localhost)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), rotas())
}
