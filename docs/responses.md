# cgql responses

Manage HTTP responses.

**Alias:** `cgql resp`

## Subcommands

### cgql responses get

Get detailed information about a specific response.

```
cgql responses get <id>
```

#### Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `id` | Yes | Response ID |

#### Output Fields

- ID — Response identifier
- Status — HTTP status code
- Length — Response body length in bytes
- RTT — Round-trip time in milliseconds
- Alteration — Whether the response was modified (NONE, MANUAL, TAMPER)
- Edited — Whether the response has been manually edited
- Created — Creation timestamp
- Raw Response — Full raw HTTP response

#### Examples

```bash
# Get response details
cgql responses get 1

# JSON output for scripting
cgql responses get 1 -o json

# Extract just the raw response body
cgql responses get 1 -o json | jq -r '.raw'
```
