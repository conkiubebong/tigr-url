# HTTP(S) URL comparison

Reference resolution follows [RFC 3986 §5.2](https://www.rfc-editor.org/rfc/rfc3986.html#section-5.2) within the HTTP(S) scope. The owned fixtures use [RFC 3986 §5.4](https://www.rfc-editor.org/rfc/rfc3986.html#section-5.4) and were independently checked against [Go net/url](https://pkg.go.dev/net/url).

| Area | Verified behavior and scope |
| --- | --- |
| Reference resolution | 40 HTTP(S) RFC examples in the interpreter and native binaries. Go comparison supplies the package's default slash for an empty authority path. Additional tests cover explicit empty delimiters, escaped dots, repeated slashes and output budgets. |
| Query encoding | Percent-encode UTF-8 bytes in input order. Go's space escape is converted from plus to percent-20 for the comparison. Four shared encoding cases match. |
| HTTP(S) parsing | Separate query and fragment even when the fragment contains a question mark. Check bracketed IPv6 and optional decimal ports, input byte budgets and percent-escape form. The implementation has a narrower authority policy than Go. |
| Outside the verified scope | IDNA, IPv6 zone identifiers, IPvFuture, arbitrary schemes, opaque URIs, browser normalization and full Rust url compatibility. |
