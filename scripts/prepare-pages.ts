import { readdir, readFile, writeFile } from 'node:fs/promises';
import { join } from 'node:path';

// The documentation tool audits against an origin, while Pages serves this site below /cogo/.
// Update generated absolute site URLs after the audit, leaving external URLs untouched.
const origin = 'https://jerichoding.github.io/';
const publicOrigin = `${origin}cogo/`;

async function updateUrls(directory: string): Promise<void> {
  for (const entry of await readdir(directory, { withFileTypes: true })) {
    const path = join(directory, entry.name);
    if (entry.isDirectory()) {
      await updateUrls(path);
    } else if (/\.(html|xml|txt|md|data)$/.test(entry.name)) {
      const original = await readFile(path, 'utf8');
      const updated = original.replaceAll(origin, publicOrigin).replaceAll(`${publicOrigin}cogo/`, publicOrigin);
      if (updated !== original) await writeFile(path, updated);
    }
  }
}

await updateUrls('dist');
