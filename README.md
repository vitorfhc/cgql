# cgql - Caido GraphQL CLI

A command-line interface for interacting with the [Caido](https://caido.io) HTTP proxy via its GraphQL API. Built for bug bounty hunters and security researchers who want to automate their workflows.

## Features

- **Requests & Responses** — List, search (HTTPQL), and inspect intercepted HTTP traffic
- **Findings** — Create, list, update, and delete security findings
- **Replay Sessions** — Manage replay sessions and collections for request replay
- **Automate Sessions** — Control smart fuzzing sessions with start/pause/resume/cancel
- **Authentication** — Securely store and test your Caido access token
- **Flexible Output** — Table (default) or JSON output for scripting
- **Robust Logging** — All operations logged to `~/.cgql/cgql.log`

## Installation

```bash
go install github.com/vitorfhc/cgql@latest
```

Or build from source:

```bash
git clone https://github.com/vitorfhc/cgql.git
cd cgql
go build -o cgql .
```

## Quick Start

### 1. Configure your Caido instance

```bash
# Interactive token prompt
cgql configure --url http://localhost:8080

# Or provide token directly
cgql configure --url http://localhost:8080 --token <your-token>

# Or use environment variable
export CGQL_TOKEN=<your-token>
cgql configure --url http://localhost:8080
```

### 2. Test the connection

```bash
cgql auth test
```

### 3. Start using it

```bash
# List recent requests
cgql requests list

# Search with HTTPQL
cgql requests list --filter "req.host = example.com"

# Get request details with raw data
cgql requests get 1

# List findings
cgql findings list

# Create a finding
cgql findings create --request-id 1 --title "XSS in search" --reporter "manual"

# JSON output for scripting
cgql requests list -o json | jq '.[] | .host'
```

## Commands

| Command | Description |
|---------|-------------|
| `cgql configure` | Set up Caido URL and access token |
| `cgql auth test` | Verify authentication works |
| `cgql requests list` | List intercepted requests |
| `cgql requests get <id>` | Get request details with raw data |
| `cgql requests delete` | Delete requests by filter |
| `cgql responses get <id>` | Get response details |
| `cgql findings list` | List findings |
| `cgql findings get <id>` | Get finding details |
| `cgql findings create` | Create a new finding |
| `cgql findings update <id>` | Update a finding |
| `cgql findings delete` | Delete findings |
| `cgql replay list` | List replay sessions |
| `cgql replay get <id>` | Get replay session details |
| `cgql replay create` | Create a replay session |
| `cgql replay delete <ids>` | Delete replay sessions |
| `cgql replay rename <id> <name>` | Rename a replay session |
| `cgql replay collections list` | List replay collections |
| `cgql replay collections create` | Create a collection |
| `cgql replay collections delete <id>` | Delete a collection |
| `cgql automate list` | List automate sessions |
| `cgql automate get <id>` | Get automate session details |
| `cgql automate create` | Create an automate session |
| `cgql automate delete <id>` | Delete an automate session |
| `cgql automate rename <id> <name>` | Rename an automate session |
| `cgql automate start <session-id>` | Start fuzzing |
| `cgql automate cancel <task-id>` | Cancel a running task |
| `cgql automate pause <task-id>` | Pause a running task |
| `cgql automate resume <task-id>` | Resume a paused task |
| `cgql automate tasks` | List running tasks |
| `cgql automate entries <session-id>` | List entries for a session |

## Global Flags

| Flag | Description | Default |
|------|-------------|---------|
| `-o, --output` | Output format (`table` or `json`) | `table` |

## Configuration

Configuration is stored in `~/.cgql/config.json`:

```json
{
  "url": "http://localhost:8080",
  "access_token": "your-token-here"
}
```

The file is created with `0600` permissions (owner read/write only).

## Logging

All operations are logged to `~/.cgql/cgql.log` in JSON format with timestamps, log levels, and error details.

## HTTPQL Filtering

The `--filter` flag on request commands accepts [HTTPQL](https://docs.caido.io/reference/features/overview/httpql) expressions:

```bash
# Filter by host
cgql requests list --filter "req.host = example.com"

# Filter by method and status
cgql requests list --filter "req.method = POST AND resp.code >= 400"

# Filter by path
cgql requests list --filter "req.path LIKE /api/*"
```

## Scripting Examples

```bash
# Export all requests as JSON
cgql requests list --first 1000 -o json > requests.json

# Find all unique hosts
cgql requests list --first 1000 -o json | jq -r '.[].host' | sort -u

# Create findings from a scanner
while IFS=, read -r req_id title; do
  cgql findings create --request-id "$req_id" --title "$title" --reporter "my-scanner"
done < findings.csv

# Monitor automate task status
cgql automate tasks -o json | jq '.[] | {id, paused, session: .entry.session.name}'
```

## Claude Code Skill

cgql includes a [Claude Code](https://claude.com/claude-code) skill that lets Claude operate Caido on your behalf — listing requests, creating findings, managing replay/automate sessions, and more.

### Install

```bash
cp -r skill/ ~/.claude/skills/Cgql
```

Once installed, Claude Code will automatically use the skill when you mention cgql, Caido requests, findings, replay, automate, or fuzzing. It runs `cgql auth test` before every operation and prompts you for credentials if needed.

## Documentation

See the [docs/](docs/) directory for detailed documentation on every command and parameter.

## License

MIT
