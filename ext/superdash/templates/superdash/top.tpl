{{template "head" .}}
<header>
<strong><a href="/_/">{{.AppName}}</a></strong>
<span class="muted">{{.Account}} ({{if .Superuser}}superuser{{else}}{{.AccountType}}{{end}})</span>
<form method="post" action="/_/logout"><button>Sign out</button></form>
</header>
<div class="shell">
{{if .Menu}}<nav aria-label="Dashboard">
{{range .Menu}}<h2>{{.Heading}}</h2>
<ul>
{{range .Links}}<li><a href="{{.Path}}"{{if .Current}} aria-current="page"{{end}}>{{.Label}}</a></li>
{{end}}</ul>
{{end}}</nav>
<script nonce="{{.Nonce}}">{ const nav = document.querySelector("nav"), here = nav.querySelector("[aria-current]"); if (here) nav.scrollTop = here.offsetTop - nav.clientHeight / 2 }</script>{{end}}
<main class="page">
