{{template "head" .}}
<main class="card signin">
<h1>One-time password</h1>
<p class="muted">Type your account's email address. A one-time password to sign in with is sent to it.</p>
{{if .Error}}<p class="err" role="alert">{{.Error}}</p>{{end}}
<form method="post" action="/_/login/otp">
<label for="email">Email</label>
<input id="email" name="email" type="email" value="{{.Identity}}" autocomplete="email" required autofocus>
<button class="primary">Send one-time password</button>
</form>
<p class="links"><a href="/_/">Back to sign in</a></p>
</main>
{{template "foot" .}}
