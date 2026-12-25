// The calls for the accounts of an auth collection.
import type { About, Call, Endpoint } from './calls'
import { answer, invalid, notFound, nothing, record, refusal, type Collection } from './example'
import * as params from './params'
import { need, may } from './params'
import { curl, dart, js, signedIn, signOut } from './sdk'

const path = (name: string, call: string) => `/api/collections/${name}/${call}`
const loading = 'An error occurred while loading the submitted data.'
const validating = 'An error occurred while validating the submitted data.'

/** Anyone can call a sign-in; the collection's Sign in rule says which accounts it lets in. */
const who = ({ authRule }: Collection) => [
  authRule === null ? { text: 'Nobody: the Sign in rule lets no account in.' }
    : authRule === '' ? { text: 'Anyone, for any account.' }
    : { text: 'Anyone, for accounts this is true for:', rule: authRule },
]
const anyone = [{ text: 'Anyone, signed in or not.' }]
const own = (name: string) => `the token of one of the ${name} accounts`

const session = (c: Collection, more = {}) => answer(200, { token: '...JWT...', record: record(c), ...more })
const needsToken = refusal(401, 'The request requires valid record authorization token.')
const otherAccount = (name: string) => refusal(403, `The request requires auth record from ${name === 'users' ? '_superusers' : 'users'} collection.`)

export const methods = ({ ctx, name, url }: About): Call => {
  const sdk = (declare: string) => `${declare} result = await pb.collection('${name}').listAuthMethods();`
  return {
    about: <p>Gets the ways to sign in to {name} that are turned on, with what an OAuth2 sign-in needs.</p>,
    who: anyone,
    code: [js(url, sdk('const')), dart(url, sdk('final')), curl('GET', url + path(name, 'auth-methods'))],
    endpoints: [{
      method: 'GET', path: path(name, 'auth-methods'), params: [params.ofFields],
      answers: [answer(200, ctx.pb().collection(name).listAuthMethods()), refusal(404, 'Missing or invalid auth collection context.')],
    }],
  }
}

export const password = ({ c, name, url }: About): Call => {
  const fields: string[] = c.passwordAuth.identityFields
  const identity = 'YOUR_' + fields.join('_OR_').toUpperCase()
  const sdk = (declare: string) => `${declare} authData = await pb.collection('${name}').authWithPassword(
  '${identity}',
  'YOUR_PASSWORD',
);`
  return {
    about: <p>Signs in with <strong>{fields.join(' or ')}</strong> and <strong>password</strong>.</p>,
    who: who(c),
    code: [
      js(url, [sdk('const'), signedIn.js, signOut].join('\n\n')),
      dart(url, [sdk('final'), signedIn.dart, signOut].join('\n\n')),
      curl('POST', url + path(name, 'auth-with-password'), { body: `{ "identity":"${identity}", "password":"YOUR_PASSWORD" }` }),
    ],
    endpoints: [{
      method: 'POST', path: path(name, 'auth-with-password'), params: [params.body(
        need('identity', `The ${fields.join(' or ')} of the account.`),
        may('identityField', 'The field identity is in, when the collection has several. Without it, PocketBase tries each.'),
        need('password', "The account's password."),
      ), params.ofRecord],
      answers: [session(c), refusal(400, 'Failed to authenticate.')],
    }],
  }
}

export const oauth2 = ({ c, name, url }: About): Call => {
  const provider = c.oauth2.providers[0]?.name ?? 'google'
  const note = `// Signs in with one call, over realtime.
//
// Register ${url}/api/oauth2-redirect
// as the redirect URL in the provider's OAuth2 app.`
  const manual = (declare: string) => `// or exchange the OAuth2 code yourself
// ${declare} authData = await pb.collection('${name}').authWithOAuth2Code(...);`
  return {
    about: <><p>Signs in with an OAuth2 provider. A new account is made the first time.</p>
      <p><a href="https://pocketone.dev/docs/authentication#sign-in-methods" target="_blank" rel="noopener">OAuth2 docs</a></p></>,
    who: who(c),
    code: [
      js(url, [`${note}
const authData = await pb.collection('${name}').authWithOAuth2({ provider: '${provider}' });`, manual('const'), signedIn.js, signOut].join('\n\n')),
      dart(url, [`${note}
final authData = await pb.collection('${name}').authWithOAuth2('${provider}', (url) async {
  await launchUrl(url);
});`, manual('final'), signedIn.dart, signOut].join('\n\n'), "import 'package:url_launcher/url_launcher.dart';\n"),
      `# exchange the OAuth2 code yourself
${curl('POST', url + path(name, 'auth-with-oauth2'), { body: `{ "provider":"${provider}", "code":"OAUTH2_CODE", "codeVerifier":"...", "redirectURL":"..." }` })}`,
    ],
    endpoints: [{
      method: 'POST', path: path(name, 'auth-with-oauth2'), params: [params.body(
        need('provider', `The provider's name, such as ${provider}.`),
        need('code', 'The authorization code the provider sent back.'),
        need('codeVerifier', 'The code verifier that belongs to the code_challenge of the first request.'),
        need('redirectURL', 'The redirect URL of the first request.'),
        may('createData', <><p>Fields for the account, when this sign-in makes one. They follow the same checks as in a create.</p><p>JSON only, so no files.</p></>, 'Object'),
      ), params.ofRecord],
      answers: [
        session(c, { meta: {
          id: 'abc123', name: 'John Doe', username: 'john.doe', email: 'test@example.com', avatarURL: 'https://example.com/avatar.png',
          accessToken: '...', refreshToken: '...', expiry: '2026-01-01 10:00:00.123Z', isNew: false, rawUser: {},
        } }),
        invalid(loading, 'provider'),
      ],
    }],
  }
}

export const otp = ({ c, name, url }: About): Call => {
  const sdk = (declare: string) => `// email a code to the account
${declare} req = await pb.collection('${name}').requestOTP('test@example.com');

// ... ask for the code from the email ...

// sign in with the request's id and the code
${declare} authData = await pb.collection('${name}').authWithOTP(
  req.otpId,
  'YOUR_OTP',
);`
  return {
    about: <><p>Signs in with a one-time code (OTP) sent by email.</p>
      <p>Signing in this way also verifies the account's email address.</p>
      <p>Asking for a code returns an <code>otpId</code> even when no account has the address, so the answer doesn't tell who has an account.</p></>,
    who: who(c),
    code: [
      js(url, [sdk('const'), signedIn.js, signOut].join('\n\n')),
      dart(url, [sdk('final'), signedIn.dart, signOut].join('\n\n')),
      `# ask for a code (sends an email if the account exists)
${curl('POST', url + path(name, 'request-otp'), { body: '{ "email":"..." }' })}

# sign in with it
${curl('POST', url + path(name, 'auth-with-otp'), { body: '{ "otpId":"...", "password":"..." }' })}`,
    ],
    endpoints: [
      {
        title: 'Ask for a code', method: 'POST', path: path(name, 'request-otp'),
        params: [params.body(need('email', "The account's email address, which gets the code if the account exists."))],
        answers: [answer(200, { otpId: 'njvv1b1lkdbpp3m' }), invalid(validating, 'email', 'validation_is_email', 'Must be a valid email address.')],
      },
      {
        title: 'Sign in with it', method: 'POST', path: path(name, 'auth-with-otp'),
        params: [params.body(need('otpId', 'The id that asking for a code returned.'), need('password', 'The code from the email.')), params.ofRecord],
        answers: [session(c), invalid(validating, 'otpId'), refusal(429, 'Too many attempts, please try again later with a new OTP.')],
      },
    ],
  }
}

export const refresh = ({ c, name, url }: About): Call => {
  const sdk = (declare: string) => `${declare} authData = await pb.collection('${name}').authRefresh();`
  return {
    about: <><p>Returns a new token and the current record of an account that's signed in.</p>
      <p>Apps usually call it when a page loads, to check that what <code>pb.authStore</code> has is still valid.</p></>,
    who: [{ text: `Accounts of ${name}, each for itself.` }],
    code: [
      js(url, `${sdk('const')}\n\n${signedIn.js}`),
      dart(url, `${sdk('final')}\n\n${signedIn.dart}`),
      curl('POST', url + path(name, 'auth-refresh'), { token: true }),
    ],
    endpoints: [{
      method: 'POST', path: path(name, 'auth-refresh'), needs: own(name), params: [params.ofRecord],
      answers: [session(c), needsToken, otherAccount(name)],
    }],
  }
}

/** A call that emails a link, and the one that confirms it with the token in the link. */
function byEmail({ name, url }: About, o: {
  about: any; who: Call['who']; before?: string; note?: string; sdk: [ask: string, confirm: string]; titles: [string, string]; paths: [string, string]
  bodies: [string, string]; ask: Partial<Endpoint>; confirm: params.Param[]
}): Call {
  const note = (mark: string) => (o.note ? o.note.split('\n').map((l) => `${mark} ${l}\n`).join('') : '')
  const sdk = `${o.before ?? ''}await pb.collection('${name}').${o.sdk[0]};

// (optional) in your own confirmation page:
${note('//')}await pb.collection('${name}').${o.sdk[1]};`
  return {
    about: o.about, who: o.who,
    code: [js(url, sdk), dart(url, sdk), `# ${o.titles[0]}
${curl('POST', url + path(name, o.paths[0]), { token: !!o.ask.needs, body: o.bodies[0] })}

# ${o.titles[1]}
${note('#')}${curl('POST', url + path(name, o.paths[1]), { body: o.bodies[1] })}`],
    endpoints: [
      { title: o.titles[0], method: 'POST', path: path(name, o.paths[0]), ...o.ask },
      { title: o.titles[1], method: 'POST', path: path(name, o.paths[1]), params: [params.body(...o.confirm)], answers: [nothing, invalid(validating, 'token')] },
    ],
  }
}

const token = need('token', 'The token from the link in the email.')
const signsOut = "it ends every token the account has,\nand verifies the account's email address"
const signsOutAbout = <p>Confirming it ends every token the account has, and verifies the account's email address.</p>

export const verification = (a: About): Call => byEmail(a, {
  about: <p>Emails a link that verifies the address of one of the {a.name} accounts.</p>,
  who: anyone,
  sdk: ["requestVerification('test@example.com')", "confirmVerification('VERIFICATION_TOKEN')"],
  titles: ['Ask for the email', 'Confirm the address'],
  paths: ['request-verification', 'confirm-verification'],
  bodies: ['{ "email":"..." }', '{ "token":"..." }'],
  ask: { params: [params.body(need('email', "The account's email address, which gets the link if the account exists."))], answers: [nothing, invalid(validating, 'email')] },
  confirm: [token],
})

export const passwordReset = (a: About): Call => byEmail(a, {
  about: <><p>Emails a link that sets a new password for one of the {a.name} accounts.</p>{signsOutAbout}</>,
  who: anyone,
  note: signsOut,
  sdk: ["requestPasswordReset('test@example.com')", `confirmPasswordReset(
  'RESET_TOKEN',
  'NEW_PASSWORD',
  'NEW_PASSWORD_CONFIRM',
)`],
  titles: ['Ask for the email', 'Set the new password'],
  paths: ['request-password-reset', 'confirm-password-reset'],
  bodies: ['{ "email":"..." }', '{ "token":"...", "password":"...", "passwordConfirm":"..." }'],
  ask: { params: [params.body(need('email', "The account's email address, which gets the link if the account exists."))], answers: [nothing, invalid(validating, 'email')] },
  confirm: [token, need('password', 'The new password.'), need('passwordConfirm', 'The new password again.')],
})

export const emailChange = (a: About): Call => byEmail(a, {
  about: <><p>Emails a link to a new address, which changes the email of one of the {a.name} accounts to it.</p>{signsOutAbout}</>,
  who: [{ text: `Accounts of ${a.name}, each for itself. Anyone with the token from the email can confirm it, with the account's password.` }],
  before: `await pb.collection('${a.name}').authWithPassword('test@example.com', '1234567890');\n\n`,
  note: signsOut,
  sdk: ["requestEmailChange('new@example.com')", `confirmEmailChange(
  'EMAIL_CHANGE_TOKEN',
  'YOUR_PASSWORD',
)`],
  titles: ['Ask for the email', 'Confirm the new address'],
  paths: ['request-email-change', 'confirm-email-change'],
  bodies: ['{ "newEmail":"..." }', '{ "token":"...", "password":"..." }'],
  ask: {
    needs: own(a.name), params: [params.body(need('newEmail', 'The new email address, which gets the link.'))],
    answers: [nothing, invalid(validating, 'newEmail'), needsToken, otherAccount(a.name)],
  },
  confirm: [token, need('password', "The account's password.")],
})

export const impersonate = ({ c, name, url }: About): Call => {
  const sdk = (declare: string, print: string) => `// sign in as a superuser
await pb.collection('_superusers').authWithPassword('test@example.com', '1234567890');

// a second client, signed in as the account for an hour
${declare} client = await pb.collection('${name}').impersonate('RECORD_ID', 3600);

${print}(client.authStore.token);`
  return {
    about: <p>Returns a token that signs in as one of the {name} accounts, without its password. The token can't be renewed.</p>,
    who: [{ text: 'Superusers only.' }],
    code: [
      js(url, sdk('const', 'console.log')), dart(url, sdk('final', 'print')),
      curl('POST', url + path(name, 'impersonate/RECORD_ID'), { token: true, body: '{ "duration":3600 }' }),
    ],
    endpoints: [{
      method: 'POST', path: path(name, 'impersonate/:id'), needs: "a superuser's token",
      params: [params.id('sign in as'), params.body(may('duration', `How many seconds the token lasts. Without it, ${c.authToken.duration}, as for every token of ${name}.`, 'Number')), params.ofRecord],
      answers: [session(c), invalid(validating, 'duration', 'validation_min_greater_equal_than_required', 'Must be no less than 0.'), needsToken, refusal(403, 'The authorized record is not allowed to perform this action.'), notFound],
    }],
  }
}
