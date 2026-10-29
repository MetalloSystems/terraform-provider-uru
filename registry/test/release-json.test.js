import assert from "node:assert/strict";
import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";

import { releaseJSON } from "../src/release-json.js";

function dist(files) {
  const dir = mkdtempSync(join(tmpdir(), "release-json-"));
  for (const [name, body] of Object.entries(files)) writeFileSync(join(dir, name), body);
  return dir;
}

const sums = `aaa  terraform-provider-uru_0.6.0_darwin_arm64.zip
bbb  terraform-provider-uru_0.6.0_linux_amd64.zip
ccc  terraform-provider-uru_0.6.0_windows_amd64.zip
ddd  terraform-provider-uru_0.6.0_manifest.json
`;
const manifest = JSON.stringify({ version: 1, metadata: { protocol_versions: ["6.0"] } });

test("describes every platform of the SHA256SUMS with its sum, the protocols and the key", () => {
  const dir = dist({
    "terraform-provider-uru_0.6.0_SHA256SUMS": sums,
    "terraform-provider-uru_0.6.0_manifest.json": manifest,
  });
  const got = releaseJSON("0.6.0", dir, "0123456789ABCDEF0123456789ABCDEF01234567", "-----BEGIN PGP PUBLIC KEY BLOCK-----\n");
  assert.deepEqual(got, {
    version: "0.6.0",
    protocols: ["6.0"],
    platforms: [
      { os: "darwin", arch: "arm64", filename: "terraform-provider-uru_0.6.0_darwin_arm64.zip", shasum: "aaa" },
      { os: "linux", arch: "amd64", filename: "terraform-provider-uru_0.6.0_linux_amd64.zip", shasum: "bbb" },
      { os: "windows", arch: "amd64", filename: "terraform-provider-uru_0.6.0_windows_amd64.zip", shasum: "ccc" },
    ],
    shasums: "terraform-provider-uru_0.6.0_SHA256SUMS",
    shasums_signature: "terraform-provider-uru_0.6.0_SHA256SUMS.sig",
    signing_keys: {
      gpg_public_keys: [{ key_id: "89ABCDEF01234567", ascii_armor: "-----BEGIN PGP PUBLIC KEY BLOCK-----\n" }],
    },
  });
});

test("refuses a SHA256SUMS without a single archive", () => {
  const dir = dist({
    "terraform-provider-uru_0.6.0_SHA256SUMS": "ddd  terraform-provider-uru_0.6.0_manifest.json\n",
    "terraform-provider-uru_0.6.0_manifest.json": manifest,
  });
  assert.throws(() => releaseJSON("0.6.0", dir, "F".repeat(40), "key"), /lists no archive/);
});

test("refuses a key that is not a full fingerprint", () => {
  const dir = dist({
    "terraform-provider-uru_0.6.0_SHA256SUMS": sums,
    "terraform-provider-uru_0.6.0_manifest.json": manifest,
  });
  assert.throws(() => releaseJSON("0.6.0", dir, "ABCDEF", "key"), /fingerprint/);
});
