// The provider registry at registry.metallo.systems: Terraform's provider
// registry protocol (https://developer.hashicorp.com/terraform/internals/provider-registry-protocol),
// which OpenTofu speaks too, plus each release's docs. Everything is read from
// the R2 bucket bound as REGISTRY, which the provider's release workflow fills:
//
//   providers/<namespace>/<type>/<version>/release.json   written last, so a
//                                                         version without it is
//                                                         not served yet
//   providers/<namespace>/<type>/<version>/<file>         zips, SHA256SUMS, .sig
//   providers/<namespace>/<type>/<version>/docs/<page>.md
import { marked } from "marked";

const DOCS_NAMESPACE = "metallo";

export default {
  async fetch(request, env) {
    if (request.method !== "GET" && request.method !== "HEAD") {
      return json({ errors: ["Method Not Allowed"] }, 405);
    }
    const url = new URL(request.url);
    const parts = pathParts(url.pathname);
    return (parts && (await route(parts, url, env.REGISTRY))) ?? notFound();
  },
};

// The path's segments, decoded, or null for a malformed escape.
function pathParts(pathname) {
  try {
    return pathname.split("/").filter(Boolean).map(decodeURIComponent);
  } catch {
    return null;
  }
}

async function route(parts, url, bucket) {
  if (parts.join("/") === ".well-known/terraform.json") {
    return json({ "providers.v1": "/v1/providers/" });
  }
  if (parts[0] === "v1" && parts[1] === "providers") {
    return providers(parts.slice(2), url, bucket);
  }
  if (parts[2] === "docs") {
    return docs(parts[0], parts[1], parts.slice(3).join("/") || "index", bucket);
  }
  return null;
}

async function providers([namespace, type, ...rest], url, bucket) {
  const prefix = `providers/${namespace}/${type}`;
  if (rest.length === 1 && rest[0] === "versions") {
    const releases = await listReleases(bucket, prefix);
    if (releases.length === 0) return null;
    return json({
      versions: releases.map((r) => ({
        version: r.version,
        protocols: r.protocols,
        platforms: r.platforms.map(({ os, arch }) => ({ os, arch })),
      })),
    });
  }
  const [version, kind, ...tail] = rest;
  if (kind === "download" && tail.length === 2) {
    const files = new URL(`/v1/${prefix}/${version}/files/`, url);
    return download(await readRelease(bucket, prefix, version), tail[0], tail[1], files);
  }
  if (kind === "files" && tail.length === 1 && !tail[0].includes("/")) {
    return file(bucket, `${prefix}/${version}/${tail[0]}`);
  }
  return null;
}

function download(release, os, arch, files) {
  const platform = release?.platforms.find((p) => p.os === os && p.arch === arch);
  if (!platform) return null;
  return json({
    protocols: release.protocols,
    os,
    arch,
    filename: platform.filename,
    download_url: new URL(platform.filename, files).href,
    shasums_url: new URL(release.shasums, files).href,
    shasums_signature_url: new URL(release.shasums_signature, files).href,
    shasum: platform.shasum,
    signing_keys: release.signing_keys,
  });
}

async function file(bucket, key) {
  const object = await bucket.get(key);
  if (!object) return null;
  const headers = new Headers();
  object.writeHttpMetadata(headers);
  return new Response(object.body, { headers });
}

async function docs(type, wanted, page, bucket) {
  const prefix = `providers/${DOCS_NAMESPACE}/${type}`;
  const version = wanted === "latest" ? latest(await listReleases(bucket, prefix)) : wanted;
  if (!version) return null;
  const object = await bucket.get(`${prefix}/${version}/docs/${page}.md`);
  if (!object) return null;
  const pages = await listDocs(bucket, `${prefix}/${version}/docs/`);
  const body = marked.parse(stripFrontMatter(await object.text()));
  const nav = pages
    .map((p) => `<li><a href="/${type}/${version}/docs${p === "index" ? "" : `/${p}`}">${p}</a></li>`)
    .join("");
  const html = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>${type} ${version}</title></head>
<body><nav><ul>${nav}</ul></nav><main>${body}</main></body>
</html>
`;
  return new Response(html, { headers: { "content-type": "text/html; charset=utf-8" } });
}

// tfplugindocs puts YAML front matter on each page for the public registries.
function stripFrontMatter(md) {
  return md.replace(/^---\n[\s\S]*?\n---\n/, "");
}

async function listReleases(bucket, prefix) {
  const versions = [];
  for await (const p of listPrefixes(bucket, `${prefix}/`)) {
    versions.push(p.slice(prefix.length + 1, -1));
  }
  versions.sort(compareVersions);
  const releases = await Promise.all(versions.map((v) => readRelease(bucket, prefix, v)));
  return releases.filter(Boolean);
}

async function readRelease(bucket, prefix, version) {
  const object = await bucket.get(`${prefix}/${version}/release.json`);
  return object ? object.json() : null;
}

async function listDocs(bucket, prefix) {
  const pages = [];
  let cursor;
  do {
    const page = await bucket.list({ prefix, cursor });
    for (const o of page.objects) pages.push(o.key.slice(prefix.length, -".md".length));
    cursor = page.truncated ? page.cursor : undefined;
  } while (cursor);
  return pages.sort((a, b) => (a === "index" ? -1 : b === "index" ? 1 : a.localeCompare(b)));
}

async function* listPrefixes(bucket, prefix) {
  let cursor;
  do {
    const page = await bucket.list({ prefix, delimiter: "/", cursor });
    yield* page.delimitedPrefixes;
    cursor = page.truncated ? page.cursor : undefined;
  } while (cursor);
}

// The newest final release, else the newest release candidate.
function latest(releases) {
  const versions = releases.map((r) => r.version);
  const finals = versions.filter((v) => !v.includes("-"));
  return (finals.length ? finals : versions).at(-1);
}

// Orders MAJOR.MINOR.PATCH and MAJOR.MINOR.PATCH-rc.N, a release candidate
// below its final release.
export function compareVersions(a, b) {
  const key = (v) => {
    const [base, rc] = v.split("-rc.");
    return [...base.split(".").map(Number), rc === undefined ? Infinity : Number(rc)];
  };
  const ka = key(a);
  const kb = key(b);
  for (let i = 0; i < ka.length; i++) {
    if (ka[i] !== kb[i]) return ka[i] < kb[i] ? -1 : 1;
  }
  return 0;
}

function json(body, status = 200) {
  return new Response(JSON.stringify(body), { status, headers: { "content-type": "application/json" } });
}

function notFound() {
  return json({ errors: ["Not Found"] }, 404);
}
