<h3>MFA Login</h3>
<% if (data.mfa) { %>
<mark>Your password is right. This account needs a second step: we emailed a one-time code to <%= data.identity %>.</mark>
<form method="post" action="/auth/login/otp">
  <input type="hidden" name="mode" value="otp-confirm" />
  <input type="hidden" name="otpId" value="<%= data.mfa.otpId %>" />
  <input type="hidden" name="identity" value="<%= data.identity %>" />
  <label>Code</label>
  <input type="text" name="otpCode" autocomplete="one-time-code" />
  <button type="submit">Finish signing in</button>
</form>
<% } else if (data.methods.mfa.enabled) { %>
<mark>MFA is on for this collection: after a password sign-in, we email a one-time code to finish (OTP must be on too).</mark>
<% } else { %>
<mark>MFA is off for this collection.</mark>
<% } %>
