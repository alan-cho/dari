export function requireURL(name: string): URL {
  const value = Bun.env[name];
  if (!value) {
    console.error(`missing environment variable ${name}`);
    process.exit(1);
  }
  try {
    return new URL(value);
  } catch {
    console.error(`${name}="${value}" is not an absolute URL`);
    process.exit(1);
  }
}
