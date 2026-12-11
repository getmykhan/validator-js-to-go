// Prints the shape of the default export of src/index.js: "function" for functions, the value for the rest.
import validator from '../../src/index.js';

const out = {};
for (const [k, v] of Object.entries(validator)) out[k] = typeof v === 'function' ? 'function' : v;
process.stdout.write(`${JSON.stringify(out)}\n`);
