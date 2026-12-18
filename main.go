package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func show(r Result) {
	fmt.Printf("ARA 2076 — Virtual Worlds Economy Notebook (demo, %s)\n", r.ReferenceDate)
	for _, g := range r.Goods {
		fmt.Printf("- %-14s %-13s price %6.0f sales %6.0f gross %9.0f share %4.1f%%\n",
			g.Name, g.Seller, g.Price, g.Sales, g.Gross, g.Share)
	}
	for _, j := range r.Jobs {
		fmt.Printf("  work %-15s %4.0fh pay %6.0f hourly %.1f\n", j.Role, j.Hours, j.Pay, j.Hourly)
	}
	fmt.Printf("gross %.0f · fees %.0f (%.0f%%) · net %.0f · top seller %s %.1f%% · HHI %.0f · governance %d/5\n",
		r.Gross, r.Fees, r.FeePct, r.Net, r.TopSeller, r.TopShare, r.HHI, r.GovScore)
	for _, rec := range r.Recommendations {
		fmt.Printf("  ! %s: %s\n", rec.Code, rec.Target)
	}
}
func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara2076 1.0.0")
	case "demo":
		show(Demo())
	case "notebook":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara2076 notebook exemplo/mercado.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(raw, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		r, err := Analyze(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		show(r)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		fmt.Println("ARA 2076 Virtual Worlds Economy Notebook at http://127.0.0.1:20760")
		if err := http.ListenAndServe("127.0.0.1:20760", handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | notebook <file.json> | grafico [out.svg] | serve | --version")
		os.Exit(2)
	}
}
