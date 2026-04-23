# AI Filename Date Extractor

> **The problem:** E-commerce platforms name their monthly sales reports differently — regex breaks.  
> **The fix:** Use AI as a fallback. It reads filenames like a human.

---

## The Problem

Imagine your system processes monthly sales reports from multiple e-commerce platforms — Amazon, Shopify, eBay, Etsy. Each platform names its files differently:

```
Amazon_Sales_April 2025.xlsx
shopify_report_Apr25.xlsx
ebay-Feburary-2025-sales.xlsx       ← typo!
etsy_Q1_2025_earnings.xlsx
FINAL_sales_III_2025_APPROVED.xlsx  ← Roman numeral!
```

Your system needs to know **which month each file covers** to process it correctly. You write regex patterns to extract the date from the filename — and they work great, until a platform uses a format you didn't anticipate:

```
❌  shopify_report_Apr25.xlsx        → PERIOD_UNKNOWN  (2-digit year)
❌  ebay-Feburary-2025-sales.xlsx    → PERIOD_UNKNOWN  (typo)
❌  etsy_Q1_2025_earnings.xlsx       → PERIOD_UNKNOWN  (quarter)
❌  amazon_sales_III_2025.xlsx       → PERIOD_UNKNOWN  (Roman numeral)
```

Every failure means someone manually correcting records. Not scalable.

## The Solution

**Regex first. AI second. Fail gracefully.**

```
File received
     │
     ▼
Regex tries to extract date from filename
     │
     ├── Regex succeeds? → Use it. Done. (fast, free, no AI needed)
     │
     └── Regex fails?
              │
              ▼
         Ask Gemini AI: "What reporting period is this filename for?"
              │
              ├── AI finds a date? → Fill it in ✅
              │
              └── AI also fails?  → Leave as-is, log it, move on ⚪
```

**No changes to existing parsers.** AI is a safety net injected above them.

## Demo Output

Run the demo and you'll see the full conversation — the prompt sent to Gemini and the raw JSON it returns back:

```
────────────────────────────────────────────────────
  TEST 3/10  Typo: 'Feburary' instead of 'February'
────────────────────────────────────────────────────

  📄 Filename : ebay-Feburary-2025-sales.xlsx
  🎯 Expect   : 02/01/2025 / February 2025

  📤 Prompt sent to Gemini:
     Extract the reporting period from this filename.
     Filename: "ebay-Feburary-2025-sales.xlsx"
     Return ONLY valid JSON: {"statement_date":"MM/DD/YYYY","payment_period":"Month YYYY"}
     ...

  ⏳ Calling Gemini AI...

  📥 Raw Gemini response:
     {"statement_date":"02/01/2025","payment_period":"February 2025"}

  ✅ statement_date : 02/01/2025
  ✅ payment_period : February 2025
```

## Test Scenarios

The demo runs 10 scenarios from easy to tricky:

| Filename | Challenge | Expected |
|---|---|---|
| `Amazon_Sales_Jun-2024.xlsx` | Standard format | June 2024 |
| `shopify_20250401_report.xlsx` | 8-digit date | April 2025 |
| `ebay-Feburary-2025-sales.xlsx` | **Typo in month** | February 2025 |
| `amazon_sales_III_2025.xlsx` | **Roman numeral** | March 2025 |
| `etsy_Q2_2025_earnings.xlsx` | **Quarter notation** | April 2025 |
| `shopify.Mar.25.report.xlsx` | **Dots + 2-digit year** | March 2025 |
| `FINAL_REVISED_v3_Amazon_March_2025_OK.xlsx` | **Date buried in noise** | March 2025 |
| `generated_20241201_statement_January_2025.xlsx` | **Two dates — pick right one** | January 2025 |
| `report_v2025_build_1203_final.xlsx` | **Version number, not a date** | empty ✅ |
| `sales_report_Q3_FY2025.xlsx` | **Fiscal year quarter** | AI decides |

## How to Run

**Step 1 — Get a free Gemini API key**

Go to [aistudio.google.com](https://aistudio.google.com) → Sign in with Google → **Get API Key** → **Create API Key**

Free tier: 20 requests/day, 5 requests/minute. More than enough for this demo.

**Step 2 — Clone and run**

```bash
git clone https://github.com/your-username/filename-date-extractor
cd filename-date-extractor
```

**Linux / Mac:**
```bash
GEMINI_API_KEY=your_key_here go run .
```

**Windows (PowerShell):**
```powershell
$env:GEMINI_API_KEY="your_key_here"; go run .
```

## How the Code Works

```go
// 1. Build a clear, example-rich prompt
prompt := fmt.Sprintf(`Extract the reporting period from this filename.
Filename: %q
Rules:
- statement_date in MM/DD/YYYY format (use 1st if no day given)
- payment_period in "Month YYYY" format
- Return empty strings if you cannot determine the date
Return ONLY valid JSON:`, filename)

// 2. Call Gemini (retries automatically on 503/429)
rawResponse, result, err := ai.ExtractDates(ctx, filename)

// 3. Use the result
fmt.Println(result.StatementDate) // "04/01/2025"
fmt.Println(result.PaymentPeriod) // "April 2025"
```

The AI always returns empty strings when unsure — it never guesses randomly.

## Project Structure

```
filename-date-extractor/
├── main.go        ← demo runner with 10 test scenarios
├── ai/
│   └── gemini.go  ← Gemini REST client with retry logic
├── go.mod
└── README.md
```

## Design Decisions

| Decision | Why |
|---|---|
| AI is fallback only | Regex is instant and free. Only call AI when regex already failed. |
| One API call per file | A 500-row report still has one filename. Call AI once, fill all rows. |
| Retry on 503 / 429 | Free tier gets busy. Retry up to 3× with backoff before giving up. |
| Empty on failure | Never guess. Return nothing so the system can degrade gracefully. |
| No SDK dependency | Pure HTTP call to Gemini REST API. Zero extra dependencies. |

## Tech Stack

- **Language:** Go (no external dependencies)
- **AI:** Google Gemini 2.5 Flash via REST API
- **Cost:** Free tier — no credit card needed

---

*This is a standalone demo of the "AI as fallback" pattern for filename-based data extraction.*  
*The same approach works anywhere filenames carry structured data that humans understand but regex doesn't.*
