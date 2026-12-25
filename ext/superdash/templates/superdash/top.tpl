{{template "head" .}}
<header>
<strong><a href="/_/">{{.AppName}}</a></strong>
<span class="muted">{{.Account}} ({{if .Superuser}}superuser{{else}}{{.AccountType}}{{end}})</span>
<form method="post" action="/_/logout"><button>Sign out</button></form>
</header>
<div class="shell">
{{if .Menu}}<nav aria-label="Dashboard">
<ul>
{{range .Menu}}<li><a href="{{.Path}}"{{with .Current}} aria-current="{{.}}"{{end}}>{{.Label}}</a></li>
{{end}}</ul>
</nav>{{end}}
<main class="page">
