import { existsSync, statSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

// Babel-style extensionless imports: ./x -> ./x.js or ./x/index.js
export async function resolve(spec, ctx, next) {
  if ((spec.startsWith('./') || spec.startsWith('../')) && ctx.parentURL) {
    const p = fileURLToPath(new URL(spec, ctx.parentURL));
    if (!/\.[mc]?js$/.test(p)) {
      if (existsSync(p + '.js')) return next(spec + '.js', ctx);
      if (existsSync(p) && statSync(p).isDirectory()) return next(spec.replace(/\/?$/, '/index.js'), ctx);
    }
  }
  return next(spec, ctx);
}
