package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealthDemoPost(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if !strings.Contains(rec.Body.String(), `"agente":"ara2076"`) ||
		!strings.Contains(rec.Body.String(), `"porta":20760`) {
		t.Fatalf("health %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var r Result
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil || r.Gross != Demo().Gross {
		t.Fatalf("demo %v %v", r.Gross, err)
	}
	body, _ := json.Marshal(DemoInput())
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/notebook", strings.NewReader(string(body))))
	if rec.Code != http.StatusOK {
		t.Fatalf("post code %d", rec.Code)
	}
}
func TestI18nParity(t *testing.T) {
	re := regexp.MustCompile(`(?s)<script id="i18n"[^>]*>(.*?)</script>`)
	m := re.FindStringSubmatch(PAGE)
	if m == nil {
		t.Fatal("no i18n block")
	}
	var d map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &d); err != nil {
		t.Fatal(err)
	}
	if len(d) != 3 || len(d["en"]) != len(d["pt"]) || len(d["en"]) != len(d["es"]) {
		t.Fatalf("parity %d %d %d", len(d["en"]), len(d["pt"]), len(d["es"]))
	}
	for k := range d["en"] {
		if _, ok := d["pt"][k]; !ok {
			t.Fatalf("pt missing %s", k)
		}
		if _, ok := d["es"][k]; !ok {
			t.Fatalf("es missing %s", k)
		}
	}
	for _, l := range []string{"en", "pt", "es"} {
		if !strings.Contains(PAGE, `data-l="`+l+`"`) {
			t.Fatalf("selector %s", l)
		}
	}
	if !strings.Contains(PAGE, "localStorage") {
		t.Fatal("localStorage")
	}
}
func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(raw), other) {
				t.Fatalf("%s missing %s", f, other)
			}
		}
	}
}
