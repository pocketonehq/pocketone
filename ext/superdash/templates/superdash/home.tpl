{{template "top" .}}
<h1>Dashboard</h1>
<p>You're signed in as {{.Account}}.</p>
{{if .Superuser}}{{if .ClassicPath}}<p>Everything else is in <a href="{{.ClassicPath}}">PocketBase's dashboard</a>, which has its own sign-in.</p>{{end}}
{{else if not .Menu}}<p class="muted">There's nothing here for your account yet.</p>{{end}}
{{template "bottom" .}}
