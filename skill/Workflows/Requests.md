# Requests Workflow

## Pre-Flight

1. Run `cgql auth test`. If it fails, use `AskUserQuestion` to get URL and token from the user, configure, and re-test.

## List Requests

```bash
cgql requests list [--filter "<HTTPQL>"] [--first N] [--order-by FIELD] [--order ASC|DESC] [--scope-id ID] [-o json]
```

Default: 20 most recent requests, ordered by ID DESC.

### HTTPQL Filter Examples

```bash
# By host
--filter "req.host = example.com"

# By method and status
--filter "req.method = POST AND resp.code >= 400"

# By path pattern
--filter "req.path LIKE /api/*"

# Combined
--filter "req.host = example.com AND req.method = POST AND resp.code = 200"
```

### Order By Values

ID, HOST, METHOD, PATH, QUERY, CREATED_AT, FILE_EXTENSION, SOURCE, RESP_STATUS_CODE, RESP_LENGTH, RESP_ROUNDTRIP_TIME

## Get Request

```bash
cgql requests get <id> [-o json]
```

Returns full request details including raw request/response data.

## Delete Requests

```bash
cgql requests delete [--filter "<HTTPQL>"] [--scope-id ID]
```

**Warning:** Irreversible. Always confirm with user before deleting.

## Scripting Patterns

```bash
# Export all requests as JSON
cgql requests list --first 1000 -o json > requests.json

# Find all unique hosts
cgql requests list --first 1000 -o json | jq -r '.[].host' | sort -u

# Get raw response body
cgql requests get 1 -o json | jq -r '.response.raw'
```
