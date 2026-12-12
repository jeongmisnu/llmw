// Copies the built site (dist/) to the root of the gh-pages branch, which GitHub Pages serves.
// Only the files a build produces are replaced; site/, README.md and .gitignore stay.
import { cpSync, rmSync, readdirSync, existsSync } from 'node:fs';
import { resolve } from 'node:path';

const dist = resolve(import.meta.dirname, 'dist');
const root = resolve(import.meta.dirname, '..');

for (const old of ['assets', 'shots', ...readdirSync(root).filter((f) => f.endsWith('.html'))]) {
  const p = resolve(root, old);
  if (existsSync(p)) rmSync(p, { recursive: true });
}
cpSync(dist, root, { recursive: true });
rmSync(dist, { recursive: true });
console.log('site copied to', root);
