package main

import (
	"fmt"
	"math"
	"sort"
)

// Virtual worlds economy notebook: goods, work and governance.
// Transparent math: gross = price*sales, platform fee, seller concentration
// (HHI), effective hourly pay, and a 5-item governance score.
type Good struct {
	Name   string  `json:"name"`
	Seller string  `json:"seller"`
	Price  float64 `json:"price"`
	Sales  float64 `json:"sales"`
}
type Job struct {
	Role  string  `json:"role"`
	Hours float64 `json:"hours"`
	Pay   float64 `json:"pay"`
}
type Governance struct {
	Voting              bool `json:"voting"`
	TransparentTreasury bool `json:"transparent_treasury"`
	AppealProcess       bool `json:"appeal_process"`
	TermLimits          bool `json:"term_limits"`
	OpenRules           bool `json:"open_rules"`
}
type Input struct {
	ReferenceDate string     `json:"reference_date"`
	FeePct        float64    `json:"fee_pct"`
	Goods         []Good     `json:"goods"`
	Jobs          []Job      `json:"jobs"`
	Governance    Governance `json:"governance"`
}
type GoodRow struct {
	Good
	Gross float64 `json:"gross"`
	Net   float64 `json:"net"`
	Share float64 `json:"share_pct"`
}
type JobRow struct {
	Job
	Hourly float64 `json:"hourly"`
}
type Rec struct {
	Code   string `json:"code"`
	Target string `json:"target"`
}
type Result struct {
	ReferenceDate   string    `json:"reference_date"`
	FeePct          float64   `json:"fee_pct"`
	Goods           []GoodRow `json:"goods"`
	Jobs            []JobRow  `json:"jobs"`
	Gross           float64   `json:"gross"`
	Fees            float64   `json:"fees"`
	Net             float64   `json:"net"`
	TopSeller       string    `json:"top_seller"`
	TopShare        float64   `json:"top_share_pct"`
	HHI             float64   `json:"hhi"`
	MeanHourly      float64   `json:"mean_hourly"`
	GovScore        int       `json:"governance_score"`
	Recommendations []Rec     `json:"recommendations"`
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }

func Analyze(in Input) (Result, error) {
	if len(in.Goods) == 0 {
		return Result{}, fmt.Errorf("goods must be a non-empty list")
	}
	if in.FeePct < 0 || in.FeePct > 90 {
		return Result{}, fmt.Errorf("fee_pct must be between 0 and 90")
	}
	r := Result{ReferenceDate: in.ReferenceDate, FeePct: in.FeePct}
	if r.ReferenceDate == "" {
		r.ReferenceDate = "2026-12-18"
	}
	bySeller := map[string]float64{}
	for _, g := range in.Goods {
		if g.Name == "" || g.Seller == "" {
			return Result{}, fmt.Errorf("each good needs name and seller")
		}
		gross := g.Price * g.Sales
		r.Goods = append(r.Goods, GoodRow{Good: g, Gross: round1(gross),
			Net: round1(gross * (1 - in.FeePct/100))})
		r.Gross += gross
		bySeller[g.Seller] += gross
	}
	r.Fees = round1(r.Gross * in.FeePct / 100)
	r.Net = round1(r.Gross - r.Fees)
	r.Gross = round1(r.Gross)
	for i := range r.Goods {
		if r.Gross > 0 {
			r.Goods[i].Share = round1(r.Goods[i].Gross / r.Gross * 100)
		}
	}
	sort.Slice(r.Goods, func(i, j int) bool { return r.Goods[i].Gross > r.Goods[j].Gross })
	sellers := make([]string, 0, len(bySeller))
	for s := range bySeller {
		sellers = append(sellers, s)
	}
	sort.Strings(sellers)
	for _, s := range sellers {
		share := 0.0
		if r.Gross > 0 {
			share = bySeller[s] / r.Gross * 100
		}
		r.HHI += share * share
		if share > r.TopShare {
			r.TopShare = round1(share)
			r.TopSeller = s
		}
	}
	r.HHI = round1(r.HHI)
	var hours, pay float64
	for _, j := range in.Jobs {
		hourly := 0.0
		if j.Hours > 0 {
			hourly = round1(j.Pay / j.Hours)
		}
		r.Jobs = append(r.Jobs, JobRow{Job: j, Hourly: hourly})
		hours += j.Hours
		pay += j.Pay
	}
	if hours > 0 {
		r.MeanHourly = round1(pay / hours)
	}
	gov := []struct {
		on   bool
		code string
	}{
		{in.Governance.Voting, "add_voting"},
		{in.Governance.TransparentTreasury, "open_treasury"},
		{in.Governance.AppealProcess, "add_appeal"},
		{in.Governance.TermLimits, "add_term_limits"},
		{in.Governance.OpenRules, "publish_rules"},
	}
	for _, g := range gov {
		if g.on {
			r.GovScore++
		} else {
			r.Recommendations = append(r.Recommendations, Rec{Code: g.code})
		}
	}
	if r.TopShare > 50 {
		r.Recommendations = append(r.Recommendations, Rec{Code: "concentration", Target: r.TopSeller})
	}
	if in.FeePct > 30 {
		r.Recommendations = append(r.Recommendations, Rec{Code: "high_fee"})
	}
	for _, j := range r.Jobs {
		if j.Hours > 0 && j.Hourly < 10 {
			r.Recommendations = append(r.Recommendations, Rec{Code: "low_hourly", Target: j.Role})
		}
	}
	if len(r.Recommendations) == 0 {
		r.Recommendations = append(r.Recommendations, Rec{Code: "all_clear"})
	}
	return r, nil
}

func DemoInput() Input {
	return Input{
		ReferenceDate: "2026-12-18", FeePct: 12,
		Goods: []Good{
			{"Dragon skin", "Mira", 120, 340},
			{"Castle plot", "Guild Atlas", 900, 45},
			{"Emote pack", "Mira", 25, 1200},
			{"Rare mount", "Kaito", 450, 80},
			{"Starter kit", "Studio Verde", 15, 5000},
		},
		Jobs: []Job{
			{"World builder", 30, 600},
			{"Event host", 12, 300},
			{"Moderator", 20, 260},
			{"Asset artist", 25, 875},
		},
		Governance: Governance{Voting: true, TransparentTreasury: true, OpenRules: true},
	}
}
func Demo() Result {
	r, _ := Analyze(DemoInput())
	return r
}
