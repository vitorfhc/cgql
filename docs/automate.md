# cgql automate

Manage automate sessions for smart fuzzing.

## Subcommands

### cgql automate list

List automate sessions.

```
cgql automate list [flags]
```

#### Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--first` | int | `20` | Number of sessions to return |

#### Table Output Columns

| Column | Description |
|--------|-------------|
| ID | Session ID |
| NAME | Session name |
| HOST | Target host |
| PORT | Target port |
| TLS | Whether connection uses TLS |
| ENTRIES | Number of entries |

#### Examples

```bash
cgql automate list
cgql automate list --first 50
cgql automate list -o json
```

---

### cgql automate get

Get detailed information about an automate session.

```
cgql automate get <id>
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `id` | Yes | Session ID |

#### Output

- Session metadata (ID, name, connection info, created timestamp)
- Settings (strategy, workers, delay, close connection, update content-length)
- List of entries

#### Examples

```bash
cgql automate get 1
cgql automate get 1 -o json
```

---

### cgql automate create

Create a new automate session.

```
cgql automate create [flags]
```

#### Flags

| Flag | Type | Description |
|------|------|-------------|
| `--source-id` | string | Create from existing request ID |

#### Examples

```bash
# Empty session
cgql automate create

# From existing request
cgql automate create --source-id 1
```

---

### cgql automate delete

Delete an automate session.

```
cgql automate delete <id>
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `id` | Yes | Session ID |

---

### cgql automate rename

Rename an automate session.

```
cgql automate rename <id> <name>
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `id` | Yes | Session ID |
| `name` | Yes | New name |

---

### cgql automate start

Start an automate task (begin fuzzing).

```
cgql automate start <session-id>
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `session-id` | Yes | Automate session ID to start |

#### Examples

```bash
cgql automate start 1
```

---

### cgql automate cancel

Cancel a running automate task.

```
cgql automate cancel <task-id>
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `task-id` | Yes | Task ID to cancel |

---

### cgql automate pause

Pause a running automate task.

```
cgql automate pause <task-id>
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `task-id` | Yes | Task ID to pause |

---

### cgql automate resume

Resume a paused automate task.

```
cgql automate resume <task-id>
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `task-id` | Yes | Task ID to resume |

---

### cgql automate tasks

List all running automate tasks.

```
cgql automate tasks
```

#### Table Output Columns

| Column | Description |
|--------|-------------|
| TASK ID | Task identifier |
| PAUSED | Whether the task is paused |
| ENTRY | Entry name and ID |
| SESSION | Session name and ID |

#### Examples

```bash
cgql automate tasks
cgql automate tasks -o json
```

---

### cgql automate entries

List entries for an automate session.

```
cgql automate entries <session-id>
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `session-id` | Yes | Automate session ID |

#### Table Output Columns

| Column | Description |
|--------|-------------|
| ID | Entry ID |
| NAME | Entry name |
| CREATED | Creation timestamp |

#### Examples

```bash
cgql automate entries 1
cgql automate entries 1 -o json
```

## Fuzzing Workflow

A typical smart fuzzing workflow:

```bash
# 1. Create a session from an intercepted request
cgql automate create --source-id <request-id>

# 2. Configure the session in the Caido UI (set payloads, placeholders, etc.)

# 3. Start fuzzing
cgql automate start <session-id>

# 4. Monitor progress
cgql automate tasks

# 5. Pause if needed
cgql automate pause <task-id>

# 6. Resume when ready
cgql automate resume <task-id>

# 7. View results
cgql automate entries <session-id>
```
