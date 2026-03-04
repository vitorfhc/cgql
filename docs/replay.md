# cgql replay

Manage replay sessions for request replay and testing.

## Subcommands

### cgql replay list

List replay sessions.

```
cgql replay list [flags]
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
| COLLECTION | Collection name |
| ACTIVE ENTRY | Active entry ID (or `-`) |

#### Examples

```bash
cgql replay list
cgql replay list --first 50
cgql replay list -o json
```

---

### cgql replay get

Get detailed information about a replay session, including its entries.

```
cgql replay get <id>
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `id` | Yes | Session ID |

#### Output

- Session metadata (ID, name, collection, active entry)
- List of entries with request info and errors

#### Examples

```bash
cgql replay get 1
cgql replay get 1 -o json
```

---

### cgql replay create

Create a new replay session.

```
cgql replay create [flags]
```

#### Flags

| Flag | Type | Description |
|------|------|-------------|
| `--collection-id` | string | Place in specific collection |
| `--source-id` | string | Create from existing request ID |

#### Examples

```bash
# Empty replay session
cgql replay create

# From existing request
cgql replay create --source-id 1

# In specific collection
cgql replay create --collection-id <collection-id> --source-id 1
```

---

### cgql replay delete

Delete one or more replay sessions.

```
cgql replay delete <ids...>
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `ids` | Yes | Session IDs to delete (space-separated) |

#### Examples

```bash
cgql replay delete 1
cgql replay delete 1 2 3
```

---

### cgql replay rename

Rename a replay session.

```
cgql replay rename <id> <name>
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `id` | Yes | Session ID |
| `name` | Yes | New name |

#### Examples

```bash
cgql replay rename 1 "Login Bypass Test"
```

---

## Collections

### cgql replay collections list

List all replay session collections.

```
cgql replay collections list
```

#### Table Output Columns

| Column | Description |
|--------|-------------|
| ID | Collection ID |
| NAME | Collection name |
| SESSIONS | Number of sessions in collection |

---

### cgql replay collections create

Create a new replay session collection.

```
cgql replay collections create --name <name>
```

#### Flags

| Flag | Type | Required | Description |
|------|------|----------|-------------|
| `--name` | string | Yes | Collection name |

#### Examples

```bash
cgql replay collections create --name "Authentication Tests"
```

---

### cgql replay collections delete

Delete a replay session collection.

```
cgql replay collections delete <id>
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `id` | Yes | Collection ID |

#### Examples

```bash
cgql replay collections delete <collection-id>
```
