# Replay Workflow

## Pre-Flight

1. Run `cgql auth test`. If it fails, use `AskUserQuestion` to get URL and token from the user, configure, and re-test.

## Sessions

### List Sessions

```bash
cgql replay list [--first N] [-o json]
```

### Get Session

```bash
cgql replay get <id> [-o json]
```

Returns session metadata and list of entries with request info.

### Create Session

```bash
cgql replay create [--source-id <request-id>] [--collection-id <collection-id>]
```

- `--source-id`: Create from an existing intercepted request
- `--collection-id`: Place in a specific collection

### Delete Sessions

```bash
cgql replay delete <id1> [id2 id3...]
```

### Rename Session

```bash
cgql replay rename <id> "<new-name>"
```

## Collections

### List Collections

```bash
cgql replay collections list [-o json]
```

### Create Collection

```bash
cgql replay collections create --name "<name>"
```

### Delete Collection

```bash
cgql replay collections delete <id>
```
