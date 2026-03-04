# Automate Workflow

## Pre-Flight

1. Run `cgql auth test`. If it fails, use `AskUserQuestion` to get URL and token from the user, configure, and re-test.

## Sessions

### List Sessions

```bash
cgql automate list [--first N] [-o json]
```

### Get Session

```bash
cgql automate get <id> [-o json]
```

Returns session metadata, connection info, settings (strategy, workers, delay), and entries.

### Create Session

```bash
cgql automate create [--source-id <request-id>]
```

### Delete Session

```bash
cgql automate delete <id>
```

### Rename Session

```bash
cgql automate rename <id> "<new-name>"
```

## Task Management

### Start Fuzzing

```bash
cgql automate start <session-id>
```

### Cancel Task

```bash
cgql automate cancel <task-id>
```

### Pause Task

```bash
cgql automate pause <task-id>
```

### Resume Task

```bash
cgql automate resume <task-id>
```

### List Running Tasks

```bash
cgql automate tasks [-o json]
```

### List Entries

```bash
cgql automate entries <session-id> [-o json]
```

## Typical Fuzzing Workflow

1. Create session from intercepted request: `cgql automate create --source-id <request-id>`
2. Configure payloads/placeholders in Caido UI
3. Start fuzzing: `cgql automate start <session-id>`
4. Monitor: `cgql automate tasks`
5. Pause/resume as needed: `cgql automate pause/resume <task-id>`
6. View results: `cgql automate entries <session-id>`
