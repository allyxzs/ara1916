package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"

func printResult(res StockResult) {
	fmt.Println(res.Headline)
	for _, r := range res.Rows {
		fmt.Printf("%-34s %-26s %s\n", r.Label, r.Value, r.Note)
	}
	fmt.Printf("yield %.1f L · extraction %.0f%% · salt %.0f g · %.0f servings\n",
		res.YieldL, res.Extraction, res.SaltG, res.Servings)
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1916 " + version)
	case "demo":
		fmt.Println("ARA 1916 — Soup and Stock Builder (demo, 2026-12-18)")
		res, err := BuildStock(DemoRequest())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "stock":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1916 stock exemplo/caldo.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req StockRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, "invalid JSON:", err)
			os.Exit(1)
		}
		res, err := BuildStock(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "grafico":
		res, _ := BuildStock(DemoRequest())
		svg := GraficoSVG(res)
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("grafico written to " + args[1])
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1916 [demo|stock <file>|grafico [path]|serve|--version]")
		os.Exit(2)
	}
}
