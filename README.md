# tigr-url

Pure Tigr URL parsing and query encoding inspired by Rust `url` and Go
`net/url`. It accepts bounded absolute HTTP(S) URLs, rejects control
characters and userinfo, and never opens a connection or handles credentials.

Install in your project:

```sh
daomai install tigr-url
```

The `tigr-url` distribution exposes `url.tg` as `url` and has no runtime module dependencies. Save this as `app.tg` and run `daomai run app.tg`:

```tigr
from url import QueryPair, encode_query, parse_url

parsed = parse_url("https://example.com:8443/search?q=Tigr")
assert parsed.scheme == "https"
assert parsed.port == 8443
print(parsed.host)
print(encode_query([QueryPair("q", "Tigr modules")]))
```

The example prints `example.com` and `q=Tigr%20modules`.

## API reference

Import each symbol with `from url import <name>`.

| API | Behavior |
| --- | --- |
| `parse_url(source: str, max_bytes: int = 8192) -> UrlParts` | Split an absolute HTTP(S) URL. A rejected input returns an empty `scheme`. An omitted path becomes `/`. |
| `UrlParts` | Holds `scheme`, `host`, `port`, `path`, `query` and `fragment`. The port is `0` if omitted. Query and fragment exclude their delimiter. |
| `encode_component(value: str, max_bytes: int = 8192) -> str` | Keep letters, digits and `-._~`, and percent-encode other accepted characters. Spaces become `%20`. Reject control characters, values above U+00FF and results over the limit by returning an empty string. |
| `QueryPair(key: str, value: str)` | Store one key and value for query composition. |
| `encode_query(pairs: list[QueryPair], max_bytes: int = 8192) -> str` | Preserve input order and duplicate keys. Join encoded `key=value` pairs with `&` without a leading `?`. Return an empty string for an empty list or any rejected component or output. |

## Repository test

Run `daomai run --strict --path . tests/url_probe.tg` from the checkout.

Licensed under [MIT](LICENSE-MIT) or [Apache-2.0](LICENSE-APACHE).


## Module map

See [MODULE_MAP.md](MODULE_MAP.md) for source ownership, public API signatures and import/dependency edges.

