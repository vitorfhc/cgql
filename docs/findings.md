# cgql findings

Manage security findings associated with intercepted requests.

## Subcommands

### cgql findings list

List findings with optional filtering by reporter.

```
cgql findings list [flags]
```

#### Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--reporter` | string | | Filter by reporter name |
| `--first` | int | `20` | Number of findings to return |
| `--order-by` | string | `ID` | Field to order by |
| `--order` | string | `DESC` | Order direction (`ASC` or `DESC`) |

#### Order By Values

- `ID` — Finding ID
- `TITLE` — Finding title
- `REPORTER` — Reporter name
- `HOST` — Target host
- `PATH` — Request path
- `CREATED_AT` — Creation timestamp

#### Examples

```bash
# List all findings
cgql findings list

# Filter by reporter
cgql findings list --reporter "my-scanner"

# Sort by creation date
cgql findings list --order-by CREATED_AT --order DESC --first 50

# JSON output
cgql findings list -o json
```

---

### cgql findings get

Get detailed information about a specific finding.

```
cgql findings get <id>
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `id` | Yes | Finding ID |

#### Output Fields

- ID, Title, Host, Path, Reporter, Hidden status, Created timestamp
- Description (if set)
- Deduplication key (if set)
- Associated request summary

#### Examples

```bash
cgql findings get 1
cgql findings get 1 -o json
```

---

### cgql findings create

Create a new finding associated with a request.

```
cgql findings create --request-id <id> --title <title> --reporter <reporter> [flags]
```

#### Flags

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--request-id` | string | Yes | ID of the request to associate |
| `--title` | string | Yes | Finding title |
| `--reporter` | string | Yes | Reporter name (e.g., tool name) |
| `--description` | string | No | Detailed description |
| `--dedupe-key` | string | No | Key for deduplication |

#### Examples

```bash
# Basic finding
cgql findings create --request-id 1 --title "XSS in search" --reporter "manual"

# With description
cgql findings create \
  --request-id 1 \
  --title "SQL Injection" \
  --reporter "sqlmap" \
  --description "Error-based SQL injection in login parameter"

# With deduplication key
cgql findings create \
  --request-id 1 \
  --title "Open Redirect" \
  --reporter "scanner" \
  --dedupe-key "open-redirect-login"
```

---

### cgql findings update

Update a finding's title or description.

```
cgql findings update <id> [flags]
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `id` | Yes | Finding ID |

#### Flags

| Flag | Type | Description |
|------|------|-------------|
| `--title` | string | New title |
| `--description` | string | New description |

#### Examples

```bash
cgql findings update 1 --title "Updated: Critical XSS"
cgql findings update 1 --description "Confirmed in production"
```

---

### cgql findings delete

Delete findings by IDs or by reporter name.

```
cgql findings delete [ids...] [flags]
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `ids` | No | Finding IDs to delete (space-separated) |

#### Flags

| Flag | Type | Description |
|------|------|-------------|
| `--reporter` | string | Delete all findings by this reporter |

#### Examples

```bash
# Delete specific findings
cgql findings delete 1 2 3

# Delete all findings from a reporter
cgql findings delete --reporter "old-scanner"
```
