# cgql auth

Authentication commands for verifying your Caido connection.

## Subcommands

### cgql auth test

Test if the saved access token is valid by querying the Caido GraphQL API.

```
cgql auth test
```

#### Description

Sends a `viewer` query to the Caido instance to verify:
- The Caido instance is reachable at the configured URL
- The access token is valid and has not expired
- The GraphQL API is responding correctly

#### Output

On success:
```
Authentication successful. Viewer ID: <user-id>
```

On failure, an error message describing the issue (connection refused, invalid token, etc.).

#### Examples

```bash
# Basic test
cgql auth test

# Test with JSON output (for scripting)
cgql auth test -o json
```
