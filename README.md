# 评审口径差异会签生成器

## 产品定位

本工具用于辅助医院等级评审材料准备阶段，快速比对**取数 SQL** 与**自然语言口径定义文档**之间的字段级差异，生成可供多部门会签的 PDF 报告。

**目标用户**：病案室主任、医务科评审专员、质控办

**核心价值**：将原本需要 1–2 周/科室的人工口径梳理工作，缩短为 SQL + 文档 → PDF 会签单的自动化流程。

## 核心功能

- **SQL 解析**：解析标准 SELECT/FROM/WHERE SQL，提取字段名、表名、条件表达式
- **口径 DSL 解析**：对自然语言口径定义进行词法分析和 AST 构建，识别分母、分子、统计口径等语义标签
- **字段映射比对**：计算 SQL 字段与口径语义的匹配度，输出差异清单（含状态标记：协商一致/待确认/已驳回）
- **PDF 会签单生成**：渲染含差异清单、会签栏、科室意见栏的 PDF，支持审计追溯

## 技术栈

- **Golang**：编译为单一二进制，CLI 交付便捷
- **go-sqlparser**：SQL 语法树解析
- **gopdf**：PDF 生成

## 目录结构

```
review-caliber-discrepancy-signoff/
├── cmd/
│   └── cli/                      # CLI 入口
├── internal/
│   ├── parser/                   # SQL 解析模块
│   ├── dsl/                      # 口径 DSL 规则引擎
│   │   └── config/               # 版本配置管理
│   ├── comparator/               # 字段映射比对引擎
│   └── pdfgen/                   # PDF 会签单生成器
├── pkg/
│   └── types/                    # 公共类型定义
├── sample/
│   ├── sql/                      # 脱敏 SQL 样例
│   └── caliber/                  # 口径定义样例
├── README.md
├── go.mod
└── .gitignore
```

## 安装

### 方式一：二进制下载（推荐）

从 Release 页面下载对应平台的压缩包，解压即可使用。

### 方式二：源码编译

```bash
# 克隆仓库
git clone <repository-url>
cd review-caliber-discrepancy-signoff

# 编译
go build -o review-caliber-discrepancy-signoff ./cmd/cli/

# 或安装到 PATH
go install ./cmd/cli/
```

### 依赖

- Go 1.21+
- 中文字体（用于 PDF 中文显示）：思源黑体 / Noto Sans CJK

## 使用方法

### 基本用法

```bash
# 比对单个 SQL 文件与口径定义文档
./review-caliber-discrepancy-signoff \
  --sql-file sample/sql/clinical_pathway_in.sql \
  --caliber-file sample/caliber/clinical_pathway_definition.txt \
  --output-dir ./output \
  --hospital-name 某市中心医院 \
  --dept-code D001 \
  --disease-code J18
```

### 完整参数说明

| 参数 | 说明 | 必填 |
|------|------|------|
| `--sql-file` | 取数 SQL 文件路径 | 是 |
| `--caliber-file` | 口径定义文档路径（支持 .txt/.pdf/.docx） | 是 |
| `--output-dir` | 输出目录 | 是 |
| `--hospital-name` | 医院名称（显示在 PDF 页眉） | 是 |
| `--dept-code` | 科室编码 | 是 |
| `--disease-code` | 病种编码 | 否 |
| `--format` | 输出格式：`pdf`（默认）/ `json` / `md` / `both` | 否 |
| `--log-level` | 日志级别：`debug` / `info` / `warn` / `error` | 否 |

### 批量比对

```bash
# 传入目录，批量比对所有 SQL 文件与口径文档
./review-caliber-discrepancy-signoff \
  --sql-dir ./sample/sql/ \
  --caliber-dir ./sample/caliber/ \
  --output-dir ./output/ \
  --hospital-name 某市中心医院
```

### 查看帮助

```bash
./review-caliber-discrepancy-signoff --help
./review-caliber-discrepancy-signoff --version
```

## 口径定义示例

口径定义文档为自然语言文本，例如：

```
入径率分母为编制床位乘以计划入径率，
分子为实际入径病人数，
统计口径为每月末定时取数，
时间范围为上一个自然月。
```

系统会识别：
- **分母**：`编制床位 * 计划入径率`
- **分子**：`实际入径病人数`
- **统计口径**：`每月末定时取数`
- **时间范围**：`上一个自然月`

## 差异状态说明

比对结果中每条字段差异会标记为以下状态之一：

| 状态 | 颜色 | 含义 |
|------|------|------|
| 协商一致 | 蓝色 | 字段匹配度 ≥ 0.8，无需进一步确认 |
| 待确认 | 黄色 | 字段匹配度 0.5–0.8，需人工确认 |
| 已驳回 | 红色 | 字段匹配度 < 0.5，存在显著差异 |

## 配置文件

支持通过 YAML 配置文件设置默认参数：

```yaml
hospital_name: 某市中心医院
default_output_dir: ./output
log_level: info
signatories:
  - 医务科
  - 质控办
  - 病案室
```

使用配置文件：

```bash
./review-caliber-discrepancy-signoff \
  --sql-file sample/sql/clinical_pathway_in.sql \
  --caliber-file sample/caliber/clinical_pathway_definition.txt \
  --config config.yaml
```

## 故障排查

### PDF 生成失败
- 检查是否安装了中文字体
- 确认输出目录有写入权限

### SQL 解析报错
- 确保 SQL 符合标准 SELECT/FROM/WHERE 格式
- 复杂子查询仅解析顶层字段

### 口径文档乱码
- PDF 扫描件请确保文本层可提取
- 推荐使用 .txt 或 .docx 格式

## 许可证

MIT License

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
