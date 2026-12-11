# tigr-url

Pure Tigr HTTP(S) URL parsing, reference resolution, and UTF-8 query encoding. The module works on strings and returns URL components or composed URLs.

## Capabilities

- Parse an absolute HTTP(S) URL, including bracketed IPv6 and optional port, and identify empty but present query and fragment delimiters.
- Resolve an HTTP(S) reference against an absolute base with dot-segment removal and query inheritance.
- Encode UTF-8 query components and ordered key/value pairs within explicit byte limits.

Distribution `tigr-url` exposes import `url` and has no Tigr module dependencies. Interpreter and native builds are tested on Windows x64 and glibc Linux x64.

## Install

```sh
daomai install tigr-url
```

The `tigr-url` distribution exposes `url.tg` as `url` and has no runtime module dependencies. Save this as `app.tg` and run `daomai run app.tg`:

```tigr
from url import QueryPair, encode_query, parse_url, resolve_url

parsed = parse_url("https://example.com:8443/search?q=Tigr")
assert parsed.scheme == "https"
assert parsed.port == 8443
print(parsed.host)
print(encode_query([QueryPair("q", "Tigr modules")]))
assert resolve_url("https://example.com/a/index", "../help") == "https://example.com/help"
```

The example prints `example.com` and `q=Tigr%20modules`.

## API reference

Import each symbol with `from url import <name>`.

| API | Behavior |
| --- | --- |
| `parse_url(source: str, max_bytes: int = 8192) -> UrlParts` | Split an absolute HTTP(S) URL within the UTF-8 byte budget. A rejected input returns an empty `scheme`. An omitted path becomes `/`. |
| `UrlParts` | Holds `scheme`, `host`, `port`, `path`, `query` and `fragment`. `has_query` and `has_fragment` indicate whether their delimiters were present. The port is `0` if omitted. |
| `resolve_url(base: str, reference: str, max_bytes: int = 8192) -> str` | Resolve an HTTP(S) reference using the rules in RFC 3986 §5.2. Inputs and result have separate UTF-8 byte limits. Return an empty string for an invalid or unsupported reference. |
| `encode_component(value: str, max_bytes: int = 8192) -> str` | Keep ASCII letters, digits and `-._~`. Percent-encode other UTF-8 bytes, with `%20` for spaces. Reject ASCII controls and results over the limit by returning an empty string. |
| `QueryPair(key: str, value: str)` | Store one key and value for query composition. |
| `encode_query(pairs: list[QueryPair], max_bytes: int = 8192) -> str` | Preserve input order and duplicate keys. Join encoded `key=value` pairs with `&` without a leading `?`. Return an empty string for an empty list or any rejected component or output. |

The authority accepts ASCII unreserved host characters or bracketed IPv6. It rejects userinfo, Unicode domain names, IPv6 zone identifiers and explicit port zero. The path and query retain existing escapes. Relative resolution normalizes literal dot segments and leaves escaped dot segments intact. UTF-8 query encoding changes non-ASCII output from prior versions. For example, `é` becomes `%C3%A9`. See [RFC 3986](https://www.rfc-editor.org/rfc/rfc3986.html) and [Go net/url](https://pkg.go.dev/net/url).

## Repository test

Run `daomai run --strict --path . tests/url_probe.tg` from the checkout.

Licensed under [MIT](LICENSE-MIT) or [Apache-2.0](LICENSE-APACHE).


## Module map

See [MODULE_MAP.md](MODULE_MAP.md) for source ownership, public API signatures and import/dependency edges.

