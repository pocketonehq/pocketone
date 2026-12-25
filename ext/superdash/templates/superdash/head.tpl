<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex"><title>{{with .Title}}{{.}} - {{end}}{{.AppName}}</title>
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
main h2{font-size:16px;margin:24px 0 0}
p{margin:0 0 12px}.muted{color:var(--muted)}
.card{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:28px}
.signin{width:100%;max-width:400px;margin:0 auto;position:relative;top:12vh}
label{display:block;font-size:13px;color:var(--muted);margin:14px 0 4px}
input{width:100%;padding:10px 12px;border:1px solid var(--line);border-radius:8px;background:var(--card);color:inherit;font:inherit}
button{font:inherit;cursor:pointer;border-radius:8px;border:1px solid var(--line);background:transparent;color:inherit;padding:6px 12px}
button.primary{width:100%;margin-top:20px;padding:11px;border:0;background:var(--accent);color:#fff;font-weight:600}
:focus-visible{outline:2px solid var(--accent);outline-offset:2px}
.err{color:var(--err);border:1px solid currentColor;border-radius:8px;padding:10px 12px;margin:14px 0 0}
header{display:flex;flex-wrap:wrap;align-items:center;gap:8px 14px;padding:12px 20px;background:var(--card);border-bottom:1px solid var(--line)}
header strong{margin-right:auto}
header a{text-decoration:none}
.shell{display:flex;align-items:flex-start}
nav ul{list-style:none;margin:0;padding:0}
nav a{text-decoration:none}
.shell>nav{flex:0 0 200px;padding:20px 12px}
.shell>nav h2{font-size:12px;font-weight:600;color:var(--muted);margin:0 0 4px;padding:0 12px}
.shell>nav ul{margin-bottom:18px}
.shell>nav a{display:block;padding:6px 12px;border-radius:8px;overflow-wrap:anywhere}
.shell>nav a:hover{background:var(--card)}
.shell>nav a[aria-current]{background:var(--card);box-shadow:inset 3px 0 var(--accent);font-weight:600}
.tabs{border-bottom:1px solid var(--line);margin:10px 0 18px}
.tabs ul{display:flex;flex-wrap:wrap;gap:0 4px}
.tabs a{display:block;padding:8px 12px;color:var(--muted);border-bottom:2px solid transparent;margin-bottom:-1px}
.tabs a:hover{color:var(--fg)}
.tabs a[aria-current]{color:var(--fg);border-color:var(--accent);font-weight:600}
main.page{flex:1;min-width:0;padding:24px 20px}
.scroll{overflow-x:auto;background:var(--card);border:1px solid var(--line);border-radius:12px;margin:14px 0}
table{border-collapse:collapse;width:100%}
th,td{text-align:left;vertical-align:top;padding:9px 14px;border-top:1px solid var(--line);max-width:380px;overflow-wrap:anywhere}
td{min-width:90px}
thead th{border-top:0;font-size:13px;color:var(--muted);font-weight:600;white-space:nowrap}
@media (max-width:700px){.shell{flex-direction:column}.shell>nav{flex:none;width:100%;padding-bottom:0}.shell>nav ul{display:flex;flex-wrap:wrap}main.page{width:100%}}
a{color:inherit}
</style></head><body>
