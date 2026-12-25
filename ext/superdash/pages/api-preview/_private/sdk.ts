// The parts most code examples share.
export const js = (url: string, code: string) => `import PocketBase from 'pocketbase';

const pb = new PocketBase('${url}');

...

${code}`

export const dart = (url: string, code: string, imports = '') => `import 'package:pocketbase/pocketbase.dart';
${imports}
final pb = PocketBase('${url}');

...

${code}`

/** One request. token: it needs, or can have, someone signed in. */
export function curl(method: string, url: string, { token = false, body = '' } = {}): string {
  return ['curl' + (method === 'GET' ? '' : ` -X ${method}`), ...[
    token && "-H 'Authorization:TOKEN'",
    body && "-H 'Content-Type:application/json'",
    body && `-d '${body}'`,
    `'${url}'`,
  ].filter(Boolean)].join(' \\\n  ')
}

const authStore = (print: string) => `// after the above you can also read who's signed in from the authStore
${print}(pb.authStore.isValid);
${print}(pb.authStore.token);
${print}(pb.authStore.record.id);`
export const signedIn = { js: authStore('console.log'), dart: authStore('print') }
export const signOut = `// sign out
pb.authStore.clear();`
