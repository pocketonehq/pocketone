{{template "head" .}}
<main class="card signin">
<h1>Forgotten password</h1>
{{if .Notice}}<p class="done" role="status">{{.Notice}}</p>
{{else}}<p class="muted">Type your account's email address. A link to set a new password is sent to it.</p>
{{if .Error}}<p class="err" role="alert">{{.Error}}</p>{{end}}
<form method="post" action="/_/login/forgot">
<label for="email">Email</label>
<input id="email" name="email" type="email" value="{{.Identity}}" autocomplete="email" required autofocus>
<button class="primary">Send link</button>
</form>{{end}}
<p class="links"><a href="/_/">Back to sign in</a></p>
</main>
{{template "foot" .}}
