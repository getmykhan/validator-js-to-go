// Prints the shape of the default export of src/index.js: "function" for functions, the value for the rest.
import validator from '../../src/index.js';

const out = {};
for (const [k, v] of Object.entries(validator)) out[k] = typeof v === 'function' ? 'function' : v;
// Behavior probe: toString must be the real sanitizer, not Object.prototype.toString.
out.toStringProbe = [null, undefined, 123, 'test', ' bar ', ''].map((x) => validator.toString(x));
process.stdout.write(`${JSON.stringify(out)}\n`);
