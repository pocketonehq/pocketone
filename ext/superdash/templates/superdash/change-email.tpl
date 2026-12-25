{{template "head" .}}
<main class="card signin">
<h1>Change your email address</h1>
<p class="muted">Type your password to change your email address to {{.Email}}.</p>
{{if .Error}}<p class="err" role="alert">{{.Error}}</p>{{end}}
<form method="post" action="/_/login/confirm-email-change">
<input type="hidden" name="token" value="{{.Token}}">
<label for="password">Password</label>
<input id="password" name="password" type="password" autocomplete="current-password" required autofocus data-reveal{{if .Errors.password}} aria-invalid="true" aria-describedby="password-error"{{end}}>
{{with .Errors.password}}<p class="wrong" id="password-error">{{.}}</p>{{end}}
<button class="primary">Change email address</button>
</form>
</main>
{{template "foot" .}}
