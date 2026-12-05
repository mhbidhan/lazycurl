const fs = require('fs');
const vm = require('vm');

function readStdin() {
  return fs.readFileSync(0, 'utf8');
}

function main() {
  const scriptPath = process.argv[2];
  const input = JSON.parse(readStdin());
  const source = fs.readFileSync(scriptPath, 'utf8');
  const logs = [];
  const pushLog = (...args) => {
    if (logs.length >= 200) return;
    const line = args.map((v) => {
      if (typeof v === 'string') return v;
      try { return JSON.stringify(v); } catch { return String(v); }
    }).join(' ');
    logs.push(line.slice(0, 4000));
  };

  const env = Object.assign({}, input.env || {});
  const hasEnv = !!input.env && typeof input.env === 'object' && !Array.isArray(input.env);
  const envApi = {
    get(name) { return Object.prototype.hasOwnProperty.call(env, name) ? env[name] : undefined; },
    set(name, value) {
      if (!hasEnv) throw new Error('no active environment');
      env[String(name)] = String(value);
    },
    unset(name) {
      if (!hasEnv) throw new Error('no active environment');
      delete env[String(name)];
    },
    all() { return Object.assign({}, env); },
  };
  const envProxy = new Proxy(envApi, {
    get(target, prop) {
      if (prop in target) return target[prop];
      if (typeof prop === 'symbol') return undefined;
      return Object.prototype.hasOwnProperty.call(env, prop) ? env[prop] : undefined;
    },
    set(target, prop, value) {
      if (typeof prop === 'symbol') return false;
      if (!hasEnv) throw new Error('no active environment');
      env[String(prop)] = String(value);
      return true;
    },
    deleteProperty(target, prop) {
      if (!hasEnv) throw new Error('no active environment');
      delete env[String(prop)];
      return true;
    },
    ownKeys() { return Reflect.ownKeys(env); },
    getOwnPropertyDescriptor(target, prop) {
      if (Object.prototype.hasOwnProperty.call(env, prop)) {
        return { configurable: true, enumerable: true, writable: true, value: env[prop] };
      }
      return undefined;
    },
  });

  function deepFreeze(obj) {
    if (!obj || typeof obj !== 'object') return obj;
    Object.freeze(obj);
    for (const k of Object.keys(obj)) deepFreeze(obj[k]);
    return obj;
  }

  const req = JSON.parse(JSON.stringify(input.request || {}));
  req.headers = Array.isArray(req.headers) ? req.headers : [];
  req.params = Array.isArray(req.params) ? req.params : [];
  req.formData = Array.isArray(req.formData) ? req.formData : [];
  req.urlencoded = Array.isArray(req.urlencoded) ? req.urlencoded : [];
  if (typeof req.method !== 'string') req.method = '';
  if (typeof req.url !== 'string') req.url = '';
  if (typeof req.bodyType !== 'string') req.bodyType = '';
  if (typeof req.bodyRawType !== 'string') req.bodyRawType = '';
  if (typeof req.body !== 'string') req.body = '';
  let res = input.response ? JSON.parse(JSON.stringify(input.response)) : undefined;
  if (res) {
    res.headers = (res.headers && typeof res.headers === 'object' && !Array.isArray(res.headers)) ? res.headers : {};
    res.cookies = Array.isArray(res.cookies) ? res.cookies : [];
    if (typeof res.statusCode !== 'number') res.statusCode = 0;
    if (typeof res.status !== 'string') res.status = '';
    if (typeof res.body !== 'string') res.body = '';
    if (typeof res.duration !== 'string') res.duration = '';
  }
  if (input.phase === 'post') {
    deepFreeze(req);
  }

  const lz = { env: envProxy, req, log: (...args) => pushLog(...args) };
  if (res !== undefined) lz.res = res;

  const consoleObj = {
    log: (...args) => pushLog(...args),
    info: (...args) => pushLog(...args),
    warn: (...args) => pushLog(...args),
    error: (...args) => pushLog(...args),
  };

  const context = vm.createContext({
    lz,
    console: consoleObj,
    JSON,
    Math,
    Date,
    String,
    Number,
    Boolean,
    Array,
    Object,
    RegExp,
    Error,
    encodeURIComponent,
    decodeURIComponent,
    encodeURI,
    decodeURI,
    parseInt,
    parseFloat,
    isNaN,
    isFinite,
  });
  // hide Node globals
  context.globalThis = context;
  context.global = context;

  vm.runInContext(source, context, { timeout: 5000, filename: 'script.js' });

  const out = { env, logs };
  if (input.phase === 'pre') out.request = req;
  if (input.phase === 'post') out.response = lz.res;
  process.stdout.write(JSON.stringify(out));
}

try {
  main();
} catch (err) {
  const msg = err && err.stack ? String(err.stack) : String(err);
  process.stderr.write(msg);
  process.exit(1);
}
