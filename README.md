# hostio-cli

A command line client for the [host.io](https://host.io) API. It supports both API families:

- **domain** — intelligence about a single domain: `web`, `dns`, `related`, `full`
- **lookup** — reverse lookups of domains by a shared attribute: `ip`, `ns`, `mx`, `asn`, `backlinks`, `redirects`, `facebook`, `twitter`, `instagram`, `email`, `gtm`, `googleanalytics`, `adsense`

Output is the raw JSON returned by the API, written to stdout. All logs go to stderr, so the output pipes cleanly into tools like `jq`.

## Installation

```sh
go install github.com/AliHzSec/hostio-cli/cmd/hostio-cli@latest
```

Or build from source:

```sh
git clone https://github.com/AliHzSec/hostio-cli.git && cd hostio-cli && go build -o hostio-cli ./cmd/hostio-cli
```

## Authentication

host.io requires an API token. The token is resolved with the following precedence:

1. `-api-token` flag
2. `HOSTIO_API_TOKEN` environment variable
3. `api-token` key in `~/.config/hostio-cli/config.yaml`

```sh
hostio-cli -mode domain -type web -target netmask.ir -api-token "YOUR_TOKEN"
export HOSTIO_API_TOKEN="YOUR_TOKEN"
```

The config file is created automatically on the first run at `~/.config/hostio-cli/config.yaml` (permissions `0600`). To use it, uncomment and fill in the `api-token` key:

```yaml
api-token: "YOUR_TOKEN"
```

Any other flag can also be set in this file; values from the file act as defaults and command line flags override them.

## Usage

```text
hostio-cli -mode <domain|lookup> -type <endpoint-type> [-target <value>] [flags]
```

The help is contextual: each step of the invocation has its own guide, shown with `-h`/`--help` or by simply stopping at that step:

```sh
hostio-cli -h                          # overview, modes and all flags
hostio-cli -mode domain -h             # endpoint types of domain mode
hostio-cli -mode lookup -t ip -h       # guide for the lookup/ip endpoint
hostio-cli -mode lookup -t ip          # same guide when no target is given (and stdin is not piped)
```

| Flag         | Description                                                              | Default |
| ------------ | ------------------------------------------------------------------------ | ------- |
| `-mode`      | API mode: `domain` or `lookup` (required)                                |         |
| `-type`      | Endpoint type within the mode (required, see lists above)                |         |
| `-target`    | Value to analyze; read from stdin when omitted                           |         |
| `-limit`     | Results per page: one of `0, 1, 5, 10, 25, 100, 250, 1000` (lookup only) | `0`     |
| `-page`      | Zero-indexed page number (lookup only)                                   | `0`     |
| `-api-token` | host.io API token                                                        |         |
| `-timeout`   | Seconds to wait per request                                              | `5`     |
| `-output`    | Also save the raw JSON output to a file                                  |         |
| `-silent`    | Suppress log output                                                      | `false` |
| `-no-color`  | Disable color in log output                                              | `false` |
| `-version`   | Display the current version                                              |         |

### Pagination (lookup mode only)

`page` is zero-indexed: `limit=50&page=5` starts at offset 250. `-limit` and `-page` are rejected with an error in `domain` mode, because those endpoints do not support pagination.

`limit=0` is a valid value per the host.io documentation, but its meaning is not documented there. hostio-cli passes it through to the API unchanged and assigns it no special behavior (it is the default; the API currently answers it with the total count and an empty result list).

## Examples

```sh
hostio-cli -mode domain -type web -target netmask.ir
hostio-cli -mode domain -type full -target netmask.ir

hostio-cli -mode lookup -type ip -target 8.8.8.8
hostio-cli -mode lookup -type ip -target 77.104.74.208 -limit 100
hostio-cli -mode lookup -type asn -target AS15169 -limit 250 -page 2
hostio-cli -mode lookup -type instagram -target google -limit 1000
hostio-cli -mode lookup -type email -target admin@google.com

# stdin instead of -target
echo "google.com" | hostio-cli -mode domain -type full
echo AS15169 | hostio-cli -mode lookup -type asn

# piping into jq; logs stay on stderr
hostio-cli -mode domain -type full -target netmask.ir | jq '.dns'

# save output to a file
hostio-cli -mode domain -type related -target netmask.ir -output related.json
```
