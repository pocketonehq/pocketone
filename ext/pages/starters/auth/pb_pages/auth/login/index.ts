// The login page shows every auth method the users collection supports.
// Each section's form posts here with a `mode`; errors are shown in the
// section that posted.
//
// MFA: when the users collection has MFA on, a password sign-in is only the
// first step. PocketBase answers with e.response.mfaId; we email a one-time
// code and show its form. Signing in with the code is the second step (Pages
// remembers the mfaId in a cookie, so /auth/login/otp needs nothing extra).
module.exports = {
  load(ctx) {
    const users = ctx.app.findCollectionByNameOrId('users')
    return {
      methods: {
        password: { enabled: users.passwordAuth.enabled },
        otp: { enabled: users.otp.enabled },
        mfa: { enabled: users.mfa.enabled },
        oauth2: {
          enabled: users.oauth2.enabled,
          providers: users.oauth2.providers.map((p) => ({
            name: p.name,
            displayName: p.displayName || p.name,
          })),
        },
      },
      errors: {},
    }
  },
  post(ctx) {
    const { mode, identity, password } = ctx.req.body()
    try {
      switch (mode) {
        case 'anonymous':
          ctx.session.signInAnonymously()
          return ctx.res.redirect('/')
        case 'password':
          ctx.session.signInWithPassword(identity, password)
          return ctx.res.redirect('/')
      }
    } catch (e) {
      if (e.response?.mfaId) {
        try {
          // second step: a one-time code by email (needs OTP on for users)
          return { identity, mfa: { otpId: ctx.session.requestOTP(identity) } }
        } catch (e2) {
          return { identity, errors: { [mode]: e2.message } }
        }
      }
      ctx.log.error(`login (${mode}) failed`, e)
      return { identity, errors: { [mode]: e.message } }
    }
  },
}
