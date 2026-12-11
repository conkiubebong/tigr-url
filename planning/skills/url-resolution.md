# HTTP(S) URL handling

Keep absolute parsing separate from URI reference resolution. Preserve delimiter presence for empty query and fragment components and retain existing percent escapes while resolving path segments. Test output byte limits after normalization. Query components are encoded as UTF-8 bytes and use percent-20 for spaces. Compare only the shared HTTP(S) subset when using Go or Rust as an oracle.
