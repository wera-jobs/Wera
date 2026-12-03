// Node test reporter for the debugging practice runner: writes each
// test's name, file and outcome as JSON to the path in WERA_RESULT.
import { writeFileSync } from 'node:fs';

export default async function* reporter(source) {
  const tests = [];
  for await (const ev of source) {
    if (ev.type !== 'test:pass' && ev.type !== 'test:fail') continue;
    const d = ev.data;
    if (d.details?.type === 'suite') continue;
    const err = d.details?.error;
    const cause = err?.cause ?? err;
    let message = '';
    if (ev.type === 'test:fail' && cause) {
      message = String(cause.message ?? cause).slice(0, 2000);
    }
    tests.push({ name: d.name, file: d.file ?? '', passed: ev.type === 'test:pass', message });
  }
  writeFileSync(process.env.WERA_RESULT, JSON.stringify({ tests }));
  yield '';
}
