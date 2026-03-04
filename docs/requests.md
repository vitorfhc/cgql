# cgql requests

Manage intercepted HTTP requests.

**Alias:** `cgql req`

## Subcommands

### cgql requests list

List intercepted requests with optional filtering and ordering.

```
cgql requests list [flags]
```

#### Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--filter` | string | | HTTPQL filter expression |
| `--first` | int | `20` | Number of requests to return |
| `--order-by` | string | `ID` | Field to order by |
| `--order` | string | `DESC` | Order direction (`ASC` or `DESC`) |
| `--scope-id` | string | | Scope ID to filter by |

#### Order By Values

- `ID` — Request ID
- `HOST` — Request host
- `METHOD` — HTTP method
- `PATH` — Request path
- `QUERY` — Query string
- `CREATED_AT` — Creation timestamp
- `FILE_EXTENSION` — File extension
- `SOURCE` — Request source
- `RESP_STATUS_CODE` — Response status code
- `RESP_LENGTH` — Response body length
- `RESP_ROUNDTRIP_TIME` — Response round-trip time

#### Examples

```bash
# List latest 20 requests
cgql requests list

# List 50 requests ordered by host
cgql requests list --first 50 --order-by HOST --order ASC

# Filter with HTTPQL
cgql requests list --filter "req.host = example.com"
cgql requests list --filter "req.method = POST AND resp.code >= 400"
cgql requests list --filter "req.path LIKE /api/*"

# Filter by scope
cgql requests list --scope-id <scope-id>

# JSON output
cgql requests list -o json
```

#### Table Output Columns

| Column | Description |
|--------|-------------|
| ID | Request ID |
| METHOD | HTTP method |
| HOST | Target host |
| PATH | Request path (truncated to 50 chars) |
| STATUS | Response status code (or `-` if no response) |
| LENGTH | Response length (or `-` if no response) |
| SOURCE | Request source (INTERCEPT, REPLAY, AUTOMATE, etc.) |

---

### cgql requests get

Get detailed information about a specific request, including raw request/response data.

```
cgql requests get <id>
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `id` | Yes | Request ID |

#### Output Fields

- ID, Method, Host, Path, Query, TLS status, Length, Source, Alteration, Created timestamp
- Response details (if available): Status, Length, RTT
- Raw request data
- Raw response data (if available)

#### Examples

```bash
# Get request details
cgql requests get 1

# JSON output
cgql requests get 1 -o json

# Pipe raw response for processing
cgql requests get 1 -o json | jq -r '.response.raw'
```

---

### cgql requests delete

Delete intercepted requests matching a filter or scope.

```
cgql requests delete [flags]
```

#### Flags

| Flag | Type | Description |
|------|------|-------------|
| `--filter` | string | HTTPQL filter expression |
| `--scope-id` | string | Scope ID to filter by |

#### Examples

```bash
# Delete by filter
cgql requests delete --filter "req.host = example.com"

# Delete by scope
cgql requests delete --scope-id <scope-id>

# Delete all (no filter)
cgql requests delete
```

**Warning:** This operation starts a background task and cannot be undone.
