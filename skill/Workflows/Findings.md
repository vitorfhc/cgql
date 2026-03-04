# Findings Workflow

## Pre-Flight

1. Run `cgql auth test`. If it fails, use `AskUserQuestion` to get URL and token from the user, configure, and re-test.

## List Findings

```bash
cgql findings list [--reporter NAME] [--first N] [--order-by FIELD] [--order ASC|DESC] [-o json]
```

Order by: ID, TITLE, REPORTER, HOST, PATH, CREATED_AT

## Get Finding

```bash
cgql findings get <id> [-o json]
```

## Create Finding

```bash
cgql findings create --request-id <id> --title <title> --reporter <reporter> [--description <desc>] [--dedupe-key <key>]
```

All three flags (`--request-id`, `--title`, `--reporter`) are required.

## Update Finding

```bash
cgql findings update <id> [--title <title>] [--description <desc>]
```

## Delete Findings

```bash
# By IDs
cgql findings delete 1 2 3

# By reporter
cgql findings delete --reporter "old-scanner"
```

**Warning:** Deletion is irreversible. Confirm with user before deleting.

## Scripting Patterns

```bash
# Batch create findings from CSV
while IFS=, read -r req_id title; do
  cgql findings create --request-id "$req_id" --title "$title" --reporter "my-scanner"
done < findings.csv
```
