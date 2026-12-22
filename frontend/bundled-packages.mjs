// Prints "name|version|directory" for each npm package in the production
// bundle and in the markdown worker. scripts/licenses.sh reads the output.
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { build } from 'vite';

const dirs = new Set();
const collect = () => ({
  name: 'collect-packages',
  buildEnd() {
    for (const id of this.getModuleIds()) {
      const dir = id.replace(/^\0/, '').match(/^[^?]*\/node_modules\/(?:@[^/]+\/)?[^/?]+(?=\/)/);
      if (dir) dirs.add(dir[0]);
    }
  },
});

await build({
  configFile: fileURLToPath(new URL('vite.config.ts', import.meta.url)),
  logLevel: 'error',
  build: { write: false },
  plugins: [collect()],
  worker: { plugins: () => [collect()] },
});

const lines = [...dirs].map((dir) => {
  const { name, version } = JSON.parse(readFileSync(`${dir}/package.json`, 'utf8'));
  return `${name}|${version}|${dir}`;
});
console.log(lines.sort().join('\n'));
