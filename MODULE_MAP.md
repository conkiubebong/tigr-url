# Module map

## Capabilities

Distribution `tigr-url` installs with `daomai install tigr-url` and exposes `import url`. Source owner `url.tg` has no import dependencies. The [README](README.md) includes a runnable consumer example.

| Capability | Public API | Verified targets |
| --- | --- | --- |
| Parse HTTP(S) authority, bracketed IPv6 and delimited components | `parse_url`, `UrlParts` | Windows x64, glibc Linux x64 |
| Resolve an HTTP(S) reference against an absolute base | `resolve_url` | Windows x64, glibc Linux x64 |
| Percent-encode UTF-8 input and compose ordered query pairs | `encode_component`, `encode_query`, `QueryPair` | Windows x64, glibc Linux x64 |

## Generated function map

The source signatures below were generated before the addition of `resolve_url`.

- Distribution/import identifiers: `url`

## Source ownership

- `url.tg`

## Public API

- `url.tg` — `encode_component(value: str, max_bytes: int = 8192)`
- `url.tg` — `encode_query(pairs: list[QueryPair], max_bytes: int = 8192)`
- `url.tg` — `parse_url(source: str, max_bytes: int = 8192)`

## Dependencies

- No import edges found.
