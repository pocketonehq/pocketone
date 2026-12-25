{{template "head" .}}
<header>
<strong>{{.AppName}}</strong>
<span class="muted">{{.Account}} ({{if .Superuser}}superuser{{else}}{{.AccountType}}{{end}})</span>
<form method="post" action="/_/logout"><button>Sign out</button></form>
</header>
<main class="page">
<h1>Dashboard</h1>
<p>You're signed in as {{.Account}}.</p>
{{if .Superuser}}{{if .ClassicPath}}<p>Collections, logs and settings are in <a href="{{.ClassicPath}}">PocketBase's dashboard</a>, which has its own sign-in.</p>{{end}}
{{else}}<p class="muted">There's nothing here for your account yet.</p>{{end}}
</main>
{{template "foot" .}}
