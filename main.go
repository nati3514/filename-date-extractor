package main

import (
	"context"
	"filename-date-extractor/ai"
	"fmt"
	"os"
	"strings"
)

func main() {
	if os.Getenv("GEMINI_API_KEY") == "" {
		fmt.Println("❌  GEMINI_API_KEY is not set.")
		fmt.Println()
		fmt.Println("Get a free key at: https://aistudio.google.com")
		fmt.Println()
		fmt.Println("Then run:")
		fmt.Println("  Linux/Mac : GEMINI_API_KEY=your_key go run .")
		fmt.Println("  Windows   : $env:GEMINI_API_KEY=\"your_key\"; go run .")
		os.Exit(1)
	}

	scenarios := []struct {
		filename string
		note     string
		expect   string
	}{
		// Standard formats — baseline
		{
			"Amazon_Sales_Jun-2024.xlsx",
			"Standard format (Mon-YYYY)",
			"06/01/2024 / June 2024",
		},
		{
			"shopify_20250401_report.xlsx",
			"8-digit date (YYYYMMDD)",
			"04/01/2025 / April 2025",
		},
		// Tricky — typo in month name
		{
			"ebay-Feburary-2025-sales.xlsx",
			"TYPO: 'Feburary' instead of 'February'",
			"02/01/2025 / February 2025",
		},
		// Tricky — Roman numerals
		{
			"amazon_sales_III_2025.xlsx",
			"ROMAN NUMERAL: III = March",
			"03/01/2025 / March 2025",
		},
		// Tricky — quarter notation
		{
			"etsy_Q2_2025_earnings.xlsx",
			"QUARTER: Q2 = April (first month of Q2)",
			"04/01/2025 / April 2025",
		},
		// Tricky — dots as separators + 2-digit year
		{
			"shopify.Mar.25.report.xlsx",
			"DOTS AS SEPARATORS + 2-digit year",
			"03/01/2025 / March 2025",
		},
		// Tricky — date buried in long noisy filename
		{
			"FINAL_REVISED_v3_Amazon_March_2025_APPROVED_BY_FINANCE.xlsx",
			"DATE BURIED in long noisy filename",
			"03/01/2025 / March 2025",
		},
		// Tricky — two dates in filename, pick the right one
		{
			"generated_20241201_statement_for_January_2025.xlsx",
			"TWO DATES: generated Dec 2024, statement Jan 2025 — pick Jan 2025",
			"01/01/2025 / January 2025",
		},
		// Should return empty — version number not a date
		{
			"report_v2025_build_1203_final.xlsx",
			"FAKE DATE: version number disguised as a date",
			"empty (no real reporting period)",
		},
		// Ambiguous — fiscal year quarter
		{
			"sales_report_Q3_FY2025.xlsx",
			"FISCAL YEAR QUARTER — genuinely ambiguous",
			"AI decides (probably July 2025)",
		},
	}

	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║     AI Filename Date Extractor — Demo                        ║")
	fmt.Println("║     E-commerce sales report date extraction via Gemini AI    ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("The system first tries regex. If regex fails, it calls AI.")
	fmt.Println("Watch how AI handles typos, Roman numerals, quarters, and noise.")
	fmt.Println()

	pass, fail, empty := 0, 0, 0

	for i, s := range scenarios {
		divider := strings.Repeat("─", 62)
		fmt.Printf("%s\n", divider)
		fmt.Printf("  TEST %d/%d  %s\n", i+1, len(scenarios), s.note)
		fmt.Printf("%s\n\n", divider)
		fmt.Printf("  📄 Filename : %s\n", s.filename)
		fmt.Printf("  🎯 Expect   : %s\n\n", s.expect)

		prompt := ai.BuildPrompt(s.filename)
		fmt.Println("  📤 Prompt sent to Gemini:")
		for _, line := range strings.Split(prompt, "\n") {
			fmt.Printf("     %s\n", line)
		}
		fmt.Println()

		fmt.Println("  ⏳ Calling Gemini AI...")
		rawResponse, result, err := ai.ExtractDates(context.Background(), s.filename)

		fmt.Printf("\n  📥 Raw Gemini response:\n     %s\n\n", rawResponse)

		if err != nil {
			fmt.Printf("  ❌ ERROR: %v\n\n", err)
			fail++
			continue
		}

		if result.StatementDate == "" && result.PaymentPeriod == "" {
			fmt.Printf("  ⚪ AI returned empty — no date found in filename\n\n")
			empty++
		} else {
			fmt.Printf("  ✅ statement_date : %s\n", result.StatementDate)
			fmt.Printf("  ✅ payment_period : %s\n\n", result.PaymentPeriod)
			pass++
		}
	}

	fmt.Printf("%s\n", strings.Repeat("═", 62))
	fmt.Printf("  Results: %d extracted  |  %d empty  |  %d errors\n", pass, empty, fail)
	fmt.Printf("%s\n\n", strings.Repeat("═", 62))
}
