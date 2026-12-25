<label for="password">{{if .Email}}New password{{else}}Password{{end}}</label>
<input id="password" name="password" type="password" autocomplete="new-password" required data-reveal{{if .Errors.password}} aria-invalid="true" aria-describedby="password-error"{{end}}>
{{with .Errors.password}}<p class="wrong" id="password-error">{{.}}</p>{{end}}
<label for="passwordConfirm">The same password again</label>
<input id="passwordConfirm" name="passwordConfirm" type="password" autocomplete="new-password" required data-reveal{{if .Errors.passwordConfirm}} aria-invalid="true" aria-describedby="passwordConfirm-error"{{end}}>
{{with .Errors.passwordConfirm}}<p class="wrong" id="passwordConfirm-error">{{.}}</p>{{end}}
