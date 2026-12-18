package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDemoTotals(t *testing.T) {
	r := Demo()
	if r.Gross != 222300 || r.Net != 195624 {
		t.Fatalf("gross/net = %v/%v", r.Gross, r.Net)
	}
	if len(r.Goods) != 5 || len(r.Jobs) != 4 {
		t.Fatalf("shape %d/%d", len(r.Goods), len(r.Jobs))
	}
}
func TestTopSellerAndHHI(t *testing.T) {
	r := Demo()
	if r.TopSeller != "Studio Verde" || r.TopShare < 30 || r.HHI <= 0 {
		t.Fatalf("top=%s share=%v hhi=%v", r.TopSeller, r.TopShare, r.HHI)
	}
}
func TestGovernanceScore(t *testing.T) {
	if Demo().GovScore != 3 {
		t.Fatalf("gov=%d", Demo().GovScore)
	}
	in := DemoInput()
	in.Governance = Governance{true, true, true, true, true}
	r, _ := Analyze(in)
	if r.GovScore != 5 {
		t.Fatalf("gov=%d", r.GovScore)
	}
}
func TestFeeValidation(t *testing.T) {
	in := DemoInput()
	in.FeePct = 95
	if _, err := Analyze(in); err == nil {
		t.Fatal("expected fee error")
	}
	in = DemoInput()
	in.Goods = nil
	if _, err := Analyze(in); err == nil {
		t.Fatal("expected goods error")
	}
}
func TestHourly(t *testing.T) {
	r := Demo()
	for _, j := range r.Jobs {
		if j.Role == "Asset artist" && j.Hourly != 35 {
			t.Fatalf("hourly=%v", j.Hourly)
		}
	}
	if r.MeanHourly <= 0 {
		t.Fatal("mean hourly")
	}
}
func TestConcentrationRec(t *testing.T) {
	in := Input{FeePct: 10, Goods: []Good{{"A", "Solo", 100, 100}, {"B", "Other", 1, 1}},
		Governance: Governance{true, true, true, true, true}}
	r, _ := Analyze(in)
	found := false
	for _, rec := range r.Recommendations {
		if rec.Code == "concentration" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing concentration rec")
	}
}
func TestExampleMatchesDemo(t *testing.T) {
	raw, err := os.ReadFile("exemplo/mercado.json")
	if err != nil {
		t.Fatal(err)
	}
	var in Input
	if err := json.Unmarshal(raw, &in); err != nil {
		t.Fatal(err)
	}
	r, err := Analyze(in)
	if err != nil || r.Gross != Demo().Gross {
		t.Fatalf("example gross %v err %v", r.Gross, err)
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "#a3e635") {
		t.Fatal("grafico")
	}
}
