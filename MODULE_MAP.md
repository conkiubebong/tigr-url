# Module map

## Capabilities

Distribution `tigr-url` installs with `daomai install tigr-url` and exposes `import url`. No module dependencies.

| Capability | Public API | Source |
| --- | --- | --- |
| WHATWG URL parse and serialize | `parse`, `parse_against`, `Url` | `url/_core.tg` |
| Percent-encoding sets, UTF-8 | `percent_encode`, `percent_decode`, `SET_*`, `utf8_decode_lossy` | `url/_pct.tg` |
| Hosts: domain, IPv4, IPv6, opaque | `parse_host`, `parse_ipv4`, `parse_ipv6`, `serialize_ipv4`, `serialize_ipv6` | `url/_host.tg` |
| IDNA and Punycode | `domain_to_ascii`, `domain_to_unicode`, `punycode_encode`, `punycode_decode` | `url/_idna.tg` |
| Unicode tables, NFC | internal | `url/_unidata.tg`, generated `url/_uts46_data.tg` |
| RFC 3986 | `split_uri`, `resolve_rfc3986`, `remove_dot_segments`, `UriRef` | `url/_rfc3986.tg` |
| Query strings | `form_urlencode`, `form_urldecode`, `encode_component`, `encode_query`, `QueryPair` | `url/_query.tg` |
| Legacy bounded HTTP(S) API | `parse_url`, `UrlParts`, `resolve_url` | `url/__init__.tg` |

Verified targets: windows-x64 (interpreter and native).

## Source ownership

- `url/__init__.tg` public exports and the legacy API
- `url/_core.tg`, `_pct.tg`, `_host.tg`, `_idna.tg`, `_unidata.tg`, `_uts46_data.tg`, `_rfc3986.tg`, `_query.tg`

## Dependencies

- No import edges outside the package.
