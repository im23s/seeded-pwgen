# seeded-pwgen

Seeded password generator for repeatable local RPC endpoint fixtures. The same length, charset, and seed always produce the same string.

## Quick start

```sh
git clone https://github.com/im23s/seeded-pwgen
cd seeded-pwgen
go run . --length 20 --seed 3
```

Example output:

```text
$ go run . --length 20 --seed 3
J8v!m2Qp#rT6xL0nA4cZ
```

The output is deterministic, not cryptographically secure. Use it for local fixtures and tests, not live credentials.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--length` | `16` | Number of characters to emit. Must be between 1 and 4096. |
| `--seed` | `1` | Integer seed for the deterministic sequence. |
| `--charset` | `all` | Character set name. |
| `--help` | | Print usage and exit. |

Supported charset names:

- `lower`: `abcdefghijklmnopqrstuvwxyz`
- `upper`: `ABCDEFGHIJKLMNOPQRSTUVWXYZ`
- `digits`: `0123456789`
- `symbols`: `!@#$%^&*()-_=+[]{};:,.?`
- `alnum`: lower + upper + digits
- `all`: lower + upper + digits + symbols

## Examples

Generate a 32-character token from digits only:

```sh
go run . --length 32 --seed 42 --charset digits
```

Generate two fixture passwords with different seeds:

```sh
go run . --length 12 --seed 7
go run . --length 12 --seed 8
```

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Password written to stdout. |
| `2` | Invalid flag, length, charset, or extra argument. |

## Tests

```sh
go test ./...
```

Table tests cover repeatability, length bounds, charset membership, and invalid input.
