<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex"><title>{{.AppName}}</title>
{{- if .ClassicPath}}
<script nonce="{{.Nonce}}">
// links made for PocketBase's own dashboard (password resets, email confirmations, first setup) look like /_/#/...
if (location.hash.startsWith("#/") && location.hash.length > 2) location.replace({{.ClassicPath}} + location.hash);
</script>
{{- end}}
<style nonce="{{.Nonce}}">
:root{--accent:{{or .Accent "#1055c9"}};--bg:#f4f4f6;--card:#fff;--fg:#16161a;--muted:#62626d;--line:#d9d9e0;--err:#b3261e;color-scheme:light dark}
@media (prefers-color-scheme:dark){:root{--bg:#121214;--card:#1c1c20;--fg:#ececf1;--muted:#a3a3ae;--line:#37373f;--err:#ff8a80}}
*{box-sizing:border-box}
body{margin:0;min-height:100vh;background:var(--bg);color:var(--fg);font:15px/1.5 system-ui,-apple-system,Segoe UI,Roboto,sans-serif}
h1{font-size:20px;margin:0 0 4px}
p{margin:0 0 12px}.muted{color:var(--muted)}
.card{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:28px}
.signin{width:100%;max-width:400px;margin:0 auto;position:relative;top:12vh}
label{display:block;font-size:13px;color:var(--muted);margin:14px 0 4px}
input,select{width:100%;padding:10px 12px;border:1px solid var(--line);border-radius:8px;background:var(--card);color:inherit;font:inherit}
button{font:inherit;cursor:pointer;border-radius:8px;border:1px solid var(--line);background:transparent;color:inherit;padding:6px 12px}
button.primary{width:100%;margin-top:20px;padding:11px;border:0;background:var(--accent);color:#fff;font-weight:600}
:focus-visible{outline:2px solid var(--accent);outline-offset:2px}
.err{color:var(--err);border:1px solid currentColor;border-radius:8px;padding:10px 12px;margin:14px 0 0}
header{display:flex;flex-wrap:wrap;align-items:center;gap:8px 14px;padding:12px 20px;background:var(--card);border-bottom:1px solid var(--line)}
header strong{margin-right:auto}
main.page{max-width:900px;margin:0 auto;padding:28px 20px}
a{color:inherit}
</style></head><body>
