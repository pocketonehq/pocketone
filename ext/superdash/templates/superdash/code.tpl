{{template "head" .}}
<main class="card signin">
<h1>One-time password</h1>
<p class="muted">{{if .Second}}One more step: a one-time password is on its way to your account's email address.{{else}}If {{.Email}} has an account that can sign in this way, a one-time password is on its way to it.{{end}}</p>
{{if .Error}}<p class="err" role="alert">{{.Error}}</p>{{end}}
<form method="post" action="/_/login/code">
<label for="code">One-time password</label>
<input id="code" name="code" autocomplete="one-time-code" autocapitalize="none" spellcheck="false" required autofocus>
<button class="primary">Sign in</button>
</form>
<form method="post" action="/_/login/otp">{{if not .Second}}<input type="hidden" name="email" value="{{.Email}}">{{end}}<button>Send another</button></form>
{{if .Second}}{{template "providers" .}}{{end}}
<p class="links"><a href="{{.Again}}">Start over</a></p>
</main>
{{template "foot" .}}
