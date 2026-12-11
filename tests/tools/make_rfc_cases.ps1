# Writes tests/data/rfc3986_cases.tsv: "base<TAB>reference" lines for the Go differential test.
$out = Join-Path $PSScriptRoot '..\data\rfc3986_cases.tsv'
$b = 'http://a/b/c/d;p?q'
$refs = 'g:h','g','./g','g/','/g','//g','?y','g?y','#s','g#s','g?y#s',';x','g;x','g;x?y#s','','.','./','..','../','../g','../..','../../','../../g','../../../g','../../../../g','/./g','/../g','g.','.g','g..','..g','./../g','./g/.','g/./h','g/../h','g;x=1/./y','g;x=1/../y','g?y/./x','g?y/../x','g#s/./x','g#s/../x','http:g','?','#','g?','g#','//h:99/p?q#f','mailto:a@b','%41/%2e/..'
$lines = @($refs | ForEach-Object { "$b`t$_" })
$lines += "http://a`tg", "http://a`t../g", "http://a`t?q", "http://a/`t../g", "http://a/x`t./", "foo://h/p/q`t../../../r", "http://u@h:8/p/q/`t//u2@h2/z", "http://h/a/b/c/..`tx", "http://h/a/b/c/.`tx"
$lines | Set-Content $out -Encoding utf8


