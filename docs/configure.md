# cgql configure

Configure the Caido instance URL and access token.

## Synopsis

```
cgql configure --url <url> [--token <token>]
```

## Description

Stores the connection settings for your Caido instance in `~/.cgql/config.json`. The configuration file is created with restrictive permissions (`0600`) to protect your access token.

## Flags

| Flag | Required | Description |
|------|----------|-------------|
| `--url` | Yes | Caido instance URL (e.g., `http://localhost:8080`) |
| `--token` | No | Caido access token |

## Token Input Methods

The access token can be provided through three methods (in order of precedence):

1. **`--token` flag** — Pass directly on the command line
2. **`CGQL_TOKEN` environment variable** — Set before running the command
3. **Interactive prompt** — If neither above is set, you'll be prompted securely (input hidden)

## Examples

```bash
# Interactive token entry
cgql configure --url http://localhost:8080

# Direct token
cgql configure --url http://localhost:8080 --token eyJhbG...

# Using environment variable
export CGQL_TOKEN=eyJhbG...
cgql configure --url http://localhost:8080

# HTTPS instance
cgql configure --url https://caido.internal:8443 --token eyJhbG...
```

## Notes

- Trailing slashes on the URL are automatically removed
- The config directory (`~/.cgql/`) is created with `0700` permissions
- The config file (`~/.cgql/config.json`) is created with `0600` permissions
