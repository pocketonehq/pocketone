{{template "head" .}}
<main class="card signin">
<h1>Set a new password</h1>
<p class="muted">For {{.Email}}.</p>
{{if .Error}}<p class="err" role="alert">{{.Error}}</p>{{end}}
<form method="post" action="/_/login/confirm-password-reset">
<input type="hidden" name="token" value="{{.Token}}">
{{template "new-password" .}}
<button class="primary">Set new password</button>
</form>
</main>
{{template "foot" .}}
