# Review Caliber Discrepancy Signoff Generator

## Product Positioning

This tool assists hospital accreditation review material preparation by quickly comparing field-level discrepancies between **SQL extraction queries** and **natural language caliber definition documents**, generating PDF reports suitable for multi-department signoff.

**Target Users**: Medical Records Office Directors, Medical Affairs Review Specialists, Quality Control Office

**Core Value**: Reduces what originally takes 1–2 weeks per department of manual caliber review work into an automated SQL + Document → PDF Signoff workflow.

## Core Features

- **SQL Parsing**: Parses standard SELECT/FROM/WHERE SQL, extracting field names, table names, and conditional expressions
- **Caliber DSL Parsing**: Performs lexical analysis and AST construction on natural language caliber definitions, identifying semantic tags such as denominators, numerators, and statistical calibers
- **Field Mapping Comparison**: Calculates match scores between SQL fields and caliber semantics, outputting a discrepancy list (with status markers: Agreed / Pending Confirmation / Rejected)
- **PDF Signoff Generation**: Renders PDF with discrepancy lists, signoff sections, and department comment fields, supporting audit traceability

## Tech Stack

- **Golang**: Compiles to a single binary for convenient CLI delivery
- **go-sqlparser**: SQL syntax tree parsing
- **gopdf**: PDF generation

## Directory Structure

```
review-caliber-discrepancy-signoff/
├── cmd/
│   └── cli/                      # CLI entry point
├── internal/
│   ├── parser/                   # SQL parsing module
│   ├── dsl/                      # Caliber DSL rule engine
│   │   └── config/               # Version configuration management
│   ├── comparator/               # Field mapping comparison engine
│   └── pdfgen/                   # PDF signoff generator
├── pkg/
│   └── types/                    # Shared type definitions
├── sample/
│   ├── sql/                      # Desensitized SQL samples
│   └── caliber/                  # Caliber definition samples
├── README.md
├── go.mod
└── .gitignore
```

## Installation

### Method 1: Binary Download (Recommended)

Download the compressed package for your platform from the Release page and extract to use.

### Method 2: Build from Source

```bash
# Clone the repository
git clone <repository-url>
cd review-caliber-discrepancy-signoff

# Build
go build -o review-caliber-discrepancy-signoff ./cmd/cli/

# Or install to PATH
go install ./cmd/cli/
```

### Dependencies

- Go 1.21+
- Chinese fonts (for PDF Chinese display): Source Han Sans / Noto Sans CJK

## Usage

### Basic Usage

```bash
# Compare a single SQL file with a caliber definition document
./review-caliber-discrepancy-signoff \
  --sql-file sample/sql/clinical_pathway_in.sql \
  --caliber-file sample/caliber/clinical_pathway_definition.txt \
  --output-dir ./output \
  --hospital-name 某市中心医院 \
  --dept-code D001 \
  --disease-code J18
```

### Complete Parameter Reference

| Parameter | Description | Required |
|-----------|-------------|----------|
| `--sql-file` | Path to the extraction SQL file | Yes |
| `--caliber-file` | Path to the caliber definition document (supports .txt/.pdf/.docx) | Yes |
| `--output-dir` | Output directory | Yes |
| `--hospital-name` | Hospital name (displayed in PDF header) | Yes |
| `--dept-code` | Department code | Yes |
| `--disease-code` | Disease code | No |
| `--format` | Output format: `pdf` (default) / `json` / `md` / `both` | No |
| `--log-level` | Log level: `debug` / `info` / `warn` / `error` | No |

### Batch Comparison

```bash
# Pass a directory to batch compare all SQL files with caliber documents
./review-caliber-discrepancy-signoff \
  --sql-dir ./sample/sql/ \
  --caliber-dir ./sample/caliber/ \
  --output-dir ./output/ \
  --hospital-name 某市中心医院
```

### View Help

```bash
./review-caliber-discrepancy-signoff --help
./review-caliber-discrepancy-signoff --version
```

## Caliber Definition Example

The caliber definition document is natural language text, for example:

```
入径率分母为编制床位乘以计划入径率，
分子为实际入径病人数，
统计口径为每月末定时取数，
时间范围为上一个自然月。
```

The system will identify:
- **Denominator**: `编制床位 * 计划入径率`
- **Numerator**: `实际入径病人数`
- **Statistical Caliber**: `每月末定时取数`
- **Time Range**: `上一个自然月`

## Discrepancy Status Reference

Each field discrepancy in the comparison results is marked with one of the following statuses:

| Status | Color | Meaning |
|--------|-------|---------|
| Agreed | Blue | Field match score ≥ 0.8, no further confirmation needed |
| Pending Confirmation | Yellow | Field match score 0.5–0.8, requires manual confirmation |
| Rejected | Red | Field match score < 0.5, significant discrepancy exists |

## Configuration File

Supports setting default parameters via YAML configuration file:

```yaml
hospital_name: 某市中心医院
default_output_dir: ./output
log_level: info
signatories:
  - 医务科
  - 质控办
  - 病案室
```

Using the configuration file:

```bash
./review-caliber-discrepancy-signoff \
  --sql-file sample/sql/clinical_pathway_in.sql \
  --caliber-file sample/caliber/clinical_pathway_definition.txt \
  --config config.yaml
```

## Troubleshooting

### PDF Generation Fails
- Check if Chinese fonts are installed
- Confirm the output directory has write permissions

### SQL Parsing Errors
- Ensure the SQL conforms to standard SELECT/FROM/WHERE format
- Complex subqueries only parse top-level fields

### Caliber Document Garbled Text
- For PDF scans, ensure the text layer is extractable
- Recommended to use .txt or .docx format

## License

MIT License

---

## Support the Author

If you find this project helpful, feel free to buy me a coffee! ☕

![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| Chain | Address |
|-------|---------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
