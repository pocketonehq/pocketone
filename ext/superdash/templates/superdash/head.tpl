<!doctype html>
<html lang="en"{{with .Scheme}} data-scheme="{{.}}"{{end}}><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex"><title>{{.AppName}}</title>
<style nonce="{{.Nonce}}">:root{--accent:{{or .Accent "#1055c9"}};--on-accent:{{.OnAccent}}}</style>
<link rel="stylesheet" href="/_/superdash.css">
<script src="/_/superdash.js" defer></script>
</head><body>
<main class="signin">
<div class="brand"><span class="mark" aria-hidden="true">{{.Mark}}</span></div>
<div class="card">
