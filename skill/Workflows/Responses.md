# Responses Workflow

## Pre-Flight

1. Run `cgql auth test`. If it fails, use `AskUserQuestion` to get URL and token from the user, configure, and re-test.

## Get Response

```bash
cgql responses get <id> [-o json]
```

Alias: `cgql resp get <id>`

### Output Fields

- ID, Status, Length, RTT, Alteration (NONE, MANUAL, TAMPER), Edited, Created, Raw Response

### Scripting

```bash
# Extract raw response body
cgql responses get 1 -o json | jq -r '.raw'
```
