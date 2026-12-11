# tigr-url

URLs for Tigr: the WHATWG URL Standard parser and serializer, RFC 3986 reference resolution, percent-encoding sets, IDNA (UTS 46) with Punycode, and query strings. Pure Tigr, no dependencies.

## Install

```sh
daomai install tigr-url
```

The distribution `tigr-url` exposes the import `url` and has no module dependencies.

```tigr
from url import parse, resolve_rfc3986, form_urldecode, domain_to_ascii

u = parse("HTTPS://User@Bücher.Example:443/a/./b/../c d?x=1#top")
assert u.ok
print(u.href())        # https://User@xn--bcher-kva.example/a/c%20d?x=1#top
print(u.host, u.port)  # xn--bcher-kva.example -1  (443 is the default port)
rel = parse("../x?y", "http://h/a/b/c")
print(rel.href())      # http://h/a/x?y
print(resolve_rfc3986("http://a/b/c/d;p?q", "../g"))  # http://a/b/g
print(domain_to_ascii("日本語。jp"))  # xn--wgv71a119e.jp
pairs = form_urldecode("a=1&b=x+y%21")
print(pairs[1].value)  # x y!
```

## API

| API | Behavior |
| --- | --- |
| `parse(source, base="") -> Url` | WHATWG basic URL parser. `ok` is False on failure and `error` says why. `parse_against(source, base_url)` takes a parsed base. |
| `Url` | Fields `scheme username password host has_host port path opaque opaque_path query has_query fragment has_fragment`. `port` is -1 when absent or the scheme default. Methods `href() origin() protocol() host_with_port() port_str() pathname() search() hash() has_credentials() is_special()`; they match the WPT field names. |
| `default_port`, `is_special_scheme` | Scheme tables. |
| `percent_encode(text, SET_*)`, `percent_decode`, `percent_decode_bytes`, `utf8_decode_lossy`, `in_set` | The percent-encode sets of the standard: `SET_C0 SET_FRAGMENT SET_QUERY SET_SPECIAL_QUERY SET_PATH SET_USERINFO SET_COMPONENT SET_FORM`. |
| `form_urlencode(pairs)`, `form_urldecode(text)` | application/x-www-form-urlencoded with `QueryPair`. |
| `parse_host(text, is_opaque)`, `parse_ipv4`, `parse_ipv6`, `serialize_ipv4`, `serialize_ipv6`, `ends_in_number` | Host parsing pieces. |
| `domain_to_ascii(domain, be_strict=False)`, `domain_to_unicode`, `punycode_encode`, `punycode_decode` | UTS 46 non-transitional processing; failure returns "". |
| `split_uri`, `UriRef`, `remove_dot_segments`, `resolve_rfc3986(base, ref)` | RFC 3986 generic syntax and strict section 5.2 resolution for any scheme. |
| `parse_url`, `UrlParts`, `resolve_url`, `encode_component`, `encode_query`, `QueryPair` | The 0.1.x bounded HTTP(S) API, kept (see Breaking changes). |

## Design

- Strings are sequences of code points, so the state machine of the standard maps one to one onto Tigr code. The parser works on the code point list and builds each serialized component once.
- The Unicode tables (UTS 46 mapping, canonical decompositions, combining classes, joining types, bidi classes, marks; Unicode 18.0.0) are generated from the Unicode Character Database by `tests/tools/gen_uts46/gen_uts46.go` into `url/_uts46_data.tg` and parsed lazily, only when a non-ASCII domain is seen. ASCII-only programs never pay for them.
- Two resolution algorithms are offered because they differ on purpose: `parse(ref, base)` is the WHATWG algorithm (backslashes, `http:g` relative to the base, dot segments in `%2e` form); `resolve_rfc3986` is the strict RFC 3986 section 5.2 algorithm.
- Failure is a value (`ok == False`), not an exception.
- Unlike Rust `url`, there are no setters; build a new string. Unlike Go `net/url`, the parser is the WHATWG one used by browsers, not the RFC 3986 one.

## Breaking changes in 0.2.0

The 0.1.x names all still exist. Behavior changed because 0.1.x implemented a stricter ad-hoc subset:

- `parse_url` and `resolve_url` now use the WHATWG parser. They accept userinfo (new fields `UrlParts.username` and `password`), Unicode and percent-encoded hosts (returned as lowercase ASCII/Punycode), backslashes as slashes, an empty port, stray `%` in paths, and `http:g`-style references. Hosts are lowercased, IPv6 is compressed (`[::ffff:192.0.2.1]` becomes `[::ffff:c000:201]`), numeric IPv4 forms are normalized, `%2e` dot segments are removed.
- `UrlParts.port` is 0 when the port is omitted or equal to the scheme default (before, an explicit default port was kept).
- Migration: compare `parse_url(x).host` after lowercasing yourself if you stored raw hosts; use `parse(x)` for the full record.

## Tests

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1 -Daomai path\to\daomai.exe
```

| Test | Result with DaoMai 0.2.4 (interpreter, `--strict`, Windows x64) |
| --- | --- |
| `tests/wpt_probe.tg`: web-platform-tests `urltestdata.json` (985 cases) | 985 / 985 |
| same inputs against the Rust `url` 2.5.9 crate (`tests/tools/rust_golden`) | 926 / 985 agree; the 59 differences are cases where the crate departs from the current WPT expectations (file URLs, empty-host references, opaque-path trailing spaces, `xn--` leniency) |
| `tests/idna_probe.tg`: WPT `toascii.json` and `IdnaTestV2.json` (2760 cases) | 2759 / 2760 |
| `tests/api_probe.tg`: percent sets, form encoding, hosts, URL records, RFC 3492 vectors, Go `x/net/idna` (24 domains) | all pass, 24 / 24 |
| `tests/rfc3986_probe.tg`: RFC 3986 section 5.4 plus Go `net/url` `ResolveReference` | all pass; 55 cases equal, 1 rejected by Go, 2 where Go drops an empty fragment |
| `tests/legacy_probe.tg`: the 0.1.x probe, updated for the changes above | pass |

Known differences: `xn--a.ß` (a Punycode label that decodes to U+0080) is accepted but WPT expects failure; Arabic ZWNJ context uses Joining_Type, but the full ContextO rules are not applied. Go cases removed from the differential list because Go deviates from RFC 3986: `//` and `///x` references (empty authority), uppercase schemes, an empty reference or `#` when the base has a fragment.

Golden data is regenerated with the tools in `tests/tools` (Go 1.27 and Rust 1.9x were used): `gen_wpt.go`, `rust_golden`, `gen_rfc3986.go`, `gen_idna.go` (needs `golang.org/x/net`), `gen_idna_wpt.go`, `gen_uts46/gen_uts46.go`.

## Performance

`tests/bench_parse.tg` parses a mix of five URLs of 22 to 82 bytes. Native build (`daomai build`, Windows x64): 40000 URLs (1.8 MB) in 1.5 s including 0.4 s start-up, about 26000 URLs/s or 1.2 MB/s. Interpreter: about 0.09 MB/s. Non-ASCII domains add the one-time table load (tens of milliseconds).

## Origin

Implemented from the specifications: [WHATWG URL Standard](https://url.spec.whatwg.org/), [RFC 3986](https://www.rfc-editor.org/rfc/rfc3986), [RFC 3492](https://www.rfc-editor.org/rfc/rfc3492), [UTS #46](https://www.unicode.org/reports/tr46/), RFC 5892 and RFC 5893. Compared with Rust `url` 2.5.9 / `idna` 1.1.0 (MIT or Apache-2.0, https://github.com/servo/rust-url) and Go `net/url` and `golang.org/x/net/idna` v0.65.0 (BSD-3-Clause), used only to produce golden vectors; none of their code is copied. Test data: web-platform-tests (BSD-3-Clause, `LICENSE-WPT.md`). Unicode data (Unicode License v3, `LICENSE-UNICODE`).

Licensed under [MIT](LICENSE-MIT) or [Apache-2.0](LICENSE-APACHE).

See [MODULE_MAP.md](MODULE_MAP.md).

