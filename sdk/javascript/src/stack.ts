import type { StackFrame } from './types';

// Parses Error.stack strings produced by V8 (Chrome/Node) and Spidermonkey (Firefox).
// We deliberately keep this small and forgiving — a partial parse is better than
// no parse.
const V8_FRAME = /^\s*at (?:(.+?) \()?(.+?):(\d+):(\d+)\)?$/;
const FF_FRAME = /^(.*?)@(.+?):(\d+):(\d+)$/;

const DEFAULT_NOT_IN_APP: RegExp[] = [
  /node_modules/,
  /sentinel-sdk/,
  /\(native\)/,
  /\[native code\]/,
];

export function parseStack(stack: string | undefined, extraNotInApp: RegExp[] = []): StackFrame[] {
  if (!stack) return [];
  const notInApp = [...DEFAULT_NOT_IN_APP, ...extraNotInApp];
  const out: StackFrame[] = [];
  for (const line of stack.split('\n')) {
    let m = line.match(V8_FRAME);
    let fn = '', file = '', lineno = 0, colno = 0;
    if (m) {
      fn = (m[1] ?? '').trim();
      file = m[2];
      lineno = Number.parseInt(m[3], 10);
      colno = Number.parseInt(m[4], 10);
    } else {
      m = line.match(FF_FRAME);
      if (!m) continue;
      fn = (m[1] ?? '').trim();
      file = m[2];
      lineno = Number.parseInt(m[3], 10);
      colno = Number.parseInt(m[4], 10);
    }
    if (!file) continue;
    const inApp = !notInApp.some((re) => re.test(file));
    out.push({ function: fn, filename: file, lineno, colno, in_app: inApp });
  }
  return out;
}
