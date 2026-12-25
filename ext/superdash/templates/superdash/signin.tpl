{{template "head" .}}
<main class="card signin">
<h1>{{.AppName}}</h1>
<p class="muted">Sign in to the dashboard</p>
{{if .Error}}<p class="err" role="alert">{{.Error}}</p>{{end}}
<form method="post" action="/_/login">
<label for="collection">Account type</label>
<select id="collection" name="collection">
{{range .AccountTypes}}<option value="{{.Collection}}"{{if .Selected}} selected{{end}}>{{.Label}}</option>
{{end}}</select>
<label for="identity">Email or username</label>
<input id="identity" name="identity" value="{{.Identity}}" autocomplete="username" autocapitalize="none" required autofocus>
<label for="password">Password</label>
<input id="password" name="password" type="password" autocomplete="current-password" required>
<button class="primary">Sign in</button>
</form>
</main>
{{template "foot" .}}
