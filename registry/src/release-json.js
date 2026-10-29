// Writes the release.json the Worker serves a version from, out of that
// version's release files, as scripts/registry-publish.sh uploads them:
//
//   node src/release-json.js <version> <dir> <key-fingerprint> <public-key-file>
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { pathToFileURL } from "node:url";

const NAME = "terraform-provider-uru";

export function releaseJSON(version, dir, fingerprint, armor) {
  if (!/^[0-9A-F]{40}$/i.test(fingerprint)) {
    throw new Error(`the signing key must be given by its 40 digit fingerprint, got: ${fingerprint}`);
  }
  const shasums = `${NAME}_${version}_SHA256SUMS`;
  const manifest = JSON.parse(readFileSync(join(dir, `${NAME}_${version}_manifest.json`), "utf8"));
  const archive = new RegExp(`^${NAME}_${version.replaceAll(".", "\\.")}_([a-z0-9]+)_([a-z0-9]+)\\.zip$`);
  const platforms = [];
  for (const line of readFileSync(join(dir, shasums), "utf8").split("\n")) {
    const [shasum, filename] = line.trim().split(/\s+/);
    const m = archive.exec(filename ?? "");
    if (m) platforms.push({ os: m[1], arch: m[2], filename, shasum });
  }
  if (platforms.length === 0) throw new Error(`${shasums} lists no archive`);
  return {
    version,
    protocols: manifest.metadata.protocol_versions,
    platforms,
    shasums,
    shasums_signature: `${shasums}.sig`,
    signing_keys: { gpg_public_keys: [{ key_id: fingerprint.slice(-16).toUpperCase(), ascii_armor: armor }] },
  };
}

if (import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [version, dir, fingerprint, keyFile] = process.argv.slice(2);
  const release = releaseJSON(version, dir, fingerprint, readFileSync(keyFile, "utf8"));
  process.stdout.write(`${JSON.stringify(release, null, 2)}\n`);
}
