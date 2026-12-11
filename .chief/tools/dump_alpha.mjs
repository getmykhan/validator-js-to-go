// Prints every table of src/lib/alpha.js as JSON; the Go port prints the same shape (dest/cmd/dump_alpha).
import * as m from '../../src/lib/alpha.js';

const patterns = (o) => Object.fromEntries(Object.entries(o).map(([k, r]) => [k, [r.source, r.flags]]));
process.stdout.write(`${JSON.stringify({
  alpha: patterns(m.alpha),
  alphanumeric: patterns(m.alphanumeric),
  decimal: m.decimal,
  alphaKeys: Object.keys(m.alpha),
  alphanumericKeys: Object.keys(m.alphanumeric),
  decimalKeys: Object.keys(m.decimal),
  englishLocales: m.englishLocales,
  arabicLocales: m.arabicLocales,
  farsiLocales: m.farsiLocales,
  bengaliLocales: m.bengaliLocales,
  dotDecimal: m.dotDecimal,
  commaDecimal: m.commaDecimal,
})}\n`);
