// Golden vectors from the Rust `url` crate. Usage: rust_golden in_wpt.tsv out.tsv
use std::fs;
use url::Url;

fn unesc(s: &str) -> String {
    let mut out = String::new();
    let mut it = s.chars();
    while let Some(c) = it.next() {
        if c == '\\' {
            match it.next() {
                Some('t') => out.push('\t'),
                Some('n') => out.push('\n'),
                Some('r') => out.push('\r'),
                Some(o) => out.push(o),
                None => {}
            }
        } else {
            out.push(c);
        }
    }
    out
}
fn esc(s: &str) -> String {
    s.replace('\\', "\\\\").replace('\t', "\\t").replace('\n', "\\n").replace('\r', "\\r")
}

fn main() {
    let a: Vec<String> = std::env::args().collect();
    let text = fs::read_to_string(&a[1]).unwrap();
    let mut out = String::new();
    for line in text.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        let has_base = f[0] == "1";
        let base = unesc(f[1]);
        let input = unesc(f[2]);
        let res = if has_base {
            match Url::parse(&base) {
                Ok(b) => b.join(&input),
                Err(e) => Err(e),
            }
        } else {
            Url::parse(&input)
        };
        match res {
            Ok(u) => out.push_str(&format!("{}\t{}\t{}\tok\t{}\n", f[0], f[1], f[2], esc(u.as_str()))),
            Err(_) => out.push_str(&format!("{}\t{}\t{}\tfail\t\n", f[0], f[1], f[2])),
        }
    }
    fs::write(&a[2], out).unwrap();
}
