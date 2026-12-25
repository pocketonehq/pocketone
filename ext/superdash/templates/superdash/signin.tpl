{{template "head" .}}
<main class="card signin">
<h1>{{.AppName}}</h1>
<p class="muted">{{if .Second}}One more step: this account signs in in two ways.{{else}}Sign in to the dashboard{{end}}</p>
{{if .Error}}<p class="err" role="alert">{{.Error}}</p>{{end}}
{{if .Password}}<form method="post" action="/_/login">
<label for="identity">Email or username</label>
<input id="identity" name="identity" value="{{.Identity}}" autocomplete="username" autocapitalize="none" required autofocus>
<label for="password">Password</label>
<input id="password" name="password" type="password" autocomplete="current-password" required data-reveal>
<button class="primary">{{if .Second}}Continue{{else}}Sign in{{end}}</button>
</form>
<p class="links"><a href="/_/login/forgot">Forgotten password</a></p>{{end}}
{{if .OTP}}{{if .Second}}<form method="post" action="/_/login/otp"><button>Email me a one-time password</button></form>
{{else}}<a class="button" href="/_/login/otp">Email me a one-time password</a>{{end}}{{end}}
{{template "providers" .}}
{{if .Second}}{{if not (or .Password .OTP .Providers)}}<p class="err" role="alert">The app has no second way to sign in turned on.</p>{{end}}
<p class="links"><a href="{{.Again}}">Start over</a></p>{{end}}
</main>
{{template "foot" .}}
