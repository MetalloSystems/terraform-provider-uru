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
  const releases = await listReleases(bucket, prefix);
  const newest = latest(releases);
  const version = wanted === "latest" ? newest : wanted;
  if (!version) return null;
  const object = await bucket.get(`${prefix}/${version}/docs/${page}.md`);
  if (!object) return null;
  const pages = await listDocs(bucket, `${prefix}/${version}/docs/`);
  const body = marked.parse(stripFrontMatter(await object.text()));
  const versions = await Promise.all(
    pickerOrder(releases.map((r) => r.version)).map(async (v) => {
      const has = v === version || page === "index" || (await bucket.head(`${prefix}/${v}/docs/${page}.md`));
      return { version: v, href: docsHref(type, v, has ? page : "index") };
    }),
  );
  const html = docsPage({ type, version, newest, page, pages, versions, body });
  return new Response(html, { headers: { "content-type": "text/html; charset=utf-8" } });
}

// The folders tfplugindocs writes pages into, in the order the page list shows
// them. Any other folder follows, by name.
const DOCS_GROUPS = { resources: "Resources", "data-sources": "Data Sources" };

// The page list: the provider's own page, then one group per folder.
function docsGroups(type, pages) {
  const groups = new Map();
  for (const p of pages.filter((p) => p !== "index")) {
    const cut = p.lastIndexOf("/");
    const folder = p.slice(0, Math.max(cut, 0));
    const name = p.slice(cut + 1);
    if (!groups.has(folder)) groups.set(folder, []);
    groups.get(folder).push({ page: p, label: folder in DOCS_GROUPS ? `${type}_${name}` : name });
  }
  const order = Object.keys(DOCS_GROUPS);
  const rank = (folder) => (order.includes(folder) ? order.indexOf(folder) : order.length);
  return [...groups]
    .sort(([a], [b]) => rank(a) - rank(b) || a.localeCompare(b))
    .map(([folder, links]) => ({ title: DOCS_GROUPS[folder] ?? folder, links }));
}

// The version picker's order: newest MAJOR.MINOR line first, and in each line
// its final releases before its release candidates, each newest first.
function pickerOrder(versions) {
  const line = (v) => `${v.split(".").slice(0, 2).join(".")}.0`;
  const rc = (v) => Number(v.includes("-"));
  return [...versions].sort((a, b) => compareVersions(line(b), line(a)) || rc(a) - rc(b) || compareVersions(b, a));
}

function docsHref(type, version, page) {
  const base = `/${encodeURIComponent(type)}/${encodeURIComponent(version)}/docs`;
  return page === "index" ? base : `${base}/${page.split("/").map(encodeURIComponent).join("/")}`;
}

// The design system's dropdown menu, drawn as a disclosure: its trigger is the
// select trigger's look, its items the menu items' with the select's check.
function versionPicker(version, newest, versions) {
  const items = versions
    .map((v) => {
      const current = v.version === version ? ' aria-current="page"' : "";
      const tag = v.version === newest ? `<span class="inline-flex ${LATEST_TAG}">latest</span>` : "";
      const check = v.version === version ? CHECK_ICON : "";
      return `<li><a href="${v.href}"${current} class="relative flex items-center gap-2.5 rounded-2xl py-2 pr-8 pl-3 text-sm font-medium outline-hidden hover:bg-accent hover:text-accent-foreground focus-visible:bg-accent focus-visible:text-accent-foreground"><span class="truncate font-mono">${escapeHTML(v.version)}</span>${tag}<span class="absolute end-2 flex size-3.5 items-center justify-center">${check}</span></a></li>`;
    })
    .join("");
  return `<details id="docs-versions" class="group/versions relative">
<summary aria-label="Version ${escapeHTML(version)}, choose another" class="flex h-8 cursor-pointer list-none items-center gap-1.5 rounded-3xl border border-transparent bg-input/50 px-3 font-mono text-xs outline-none transition-[color,box-shadow,background-color] hover:bg-input focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/30 [&::-webkit-details-marker]:hidden">${escapeHTML(version)}${CHEVRON_ICON}</summary>
<div class="scroll-thin absolute top-full right-0 z-20 mt-1 max-h-[calc(100svh-4.5rem)] w-60 overflow-y-auto rounded-3xl bg-popover p-1.5 text-popover-foreground shadow-lg ring-1 ring-foreground/5 sm:right-auto sm:left-0 dark:ring-foreground/10">
<p id="docs-versions-label" class="px-3 py-2.5 text-xs text-muted-foreground">Versions</p>
<ul aria-labelledby="docs-versions-label">${items}</ul>
</div>
</details>`;
}

function docsPage({ type, version, newest, page, pages, versions, body }) {
  const link = ({ page: p, label }) => {
    const href = docsHref(type, version, p);
    const current = p === page ? ' aria-current="page"' : "";
    return `<a href="${href}"${current} class="block truncate rounded-md px-2 py-1.5 text-sm text-foreground/80 hover:bg-muted hover:text-foreground aria-[current=page]:bg-primary/10 aria-[current=page]:font-medium aria-[current=page]:text-primary">${escapeHTML(label)}</a>`;
  };
  const groups = docsGroups(type, pages)
    .map(
      ({ title, links }) =>
        `<h2 class="mt-6 mb-1 px-2 text-xs font-semibold uppercase tracking-wide text-muted-foreground">${escapeHTML(title)}</h2>` +
        `<ul>${links.map((l) => `<li>${link(l)}</li>`).join("")}</ul>`,
    )
    .join("");
  const latestHref = `/${encodeURIComponent(type)}/latest/docs`;
  let status = "";
  if (version === newest) {
    status = `<span class="hidden sm:inline-flex ${LATEST_TAG}">latest</span>`;
  } else if (newest) {
    status = `<a href="${latestHref}" class="hidden text-sm text-primary underline-offset-2 hover:underline sm:inline-flex">Go to the latest version</a>`;
  }
  const label = page === "index" ? "Provider" : page.slice(page.lastIndexOf("/") + 1);
  return `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${escapeHTML(label)} | ${escapeHTML(type)} ${escapeHTML(version)}</title>
<script>${THEME_SCRIPT}</script>
<link rel="stylesheet" href="${STYLESHEET}">
<link rel="icon" href="${FAVICON}" type="image/svg+xml">
</head>
<body class="group min-h-svh antialiased">
<header class="sticky top-0 z-10 border-b bg-card">
<div class="mx-auto flex h-14 max-w-7xl items-center gap-3 px-4">
<input type="checkbox" id="docs-nav" class="peer sr-only md:hidden">
<label for="docs-nav" class="-ml-2 flex size-9 cursor-pointer items-center justify-center rounded-md hover:bg-muted peer-focus-visible:ring-2 peer-focus-visible:ring-ring md:hidden">${MENU_ICON}<span class="sr-only">Pages</span></label>
<a href="${latestHref}" class="font-semibold tracking-tight whitespace-nowrap">Uru Terraform Provider</a>
${versionPicker(version, newest, versions)}
${status}
</div>
</header>
<div class="mx-auto max-w-7xl md:grid md:grid-cols-[16rem_minmax(0,1fr)] md:gap-10 md:px-4">
<nav aria-label="Pages" class="scroll-thin hidden border-b bg-card px-4 py-4 group-has-[#docs-nav:checked]:block md:sticky md:top-14 md:block md:h-[calc(100svh-3.5rem)] md:overflow-y-auto md:border-b-0 md:bg-transparent md:px-0 md:py-8">
${link({ page: "index", label: "Provider" })}
${groups}
</nav>
<main class="min-w-0 px-4 py-8 md:px-0">
<article class="docs-content max-w-3xl">${body}</article>
</main>
</div>
<script>${PICKER_SCRIPT}</script>
</body>
</html>
`;
}

// Served by Workers Static Assets from what npm run build writes to dist/.
const STYLESHEET = "/assets/docs.css";
const FAVICON = "/assets/favicon.svg";

// The design system's theme pick, as its README has every app make it before
// the first paint: dark unless the uru-theme key says light.
const THEME_SCRIPT =
  "(function(){try{if(localStorage.getItem('uru-theme') !== 'light'){document.documentElement.classList.add('dark');}}catch(e){document.documentElement.classList.add('dark');}})();";

// lucide's menu icon.
const MENU_ICON =
  '<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 5h16"/><path d="M4 12h16"/><path d="M4 19h16"/></svg>';

// lucide's chevron-down and check icons.
const CHEVRON_ICON =
  '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" class="pointer-events-none size-4 shrink-0 text-muted-foreground transition-transform group-open/versions:rotate-180"><path d="m6 9 6 6 6-6"/></svg>';
const CHECK_ICON =
  '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" class="size-4"><path d="M20 6 9 17l-5-5"/></svg>';

// The design system's badge, in the primary tint the active page link uses.
const LATEST_TAG = "h-5 shrink-0 items-center rounded-3xl bg-primary/10 px-2 text-xs font-medium text-primary";

// A disclosure closes only from its summary. The picker also closes on Escape,
// handing focus back to its summary, and on a click outside it.
const PICKER_SCRIPT =
  "(function(){var d=document.getElementById('docs-versions');document.addEventListener('keydown',function(e){if(e.key==='Escape'&&d.open){d.open=false;d.querySelector('summary').focus();}});document.addEventListener('click',function(e){if(d.open&&!d.contains(e.target)){d.open=false;}});})();";

const HTML_ESCAPES = { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" };

function escapeHTML(s) {
  return s.replace(/[&<>"']/g, (c) => HTML_ESCAPES[c]);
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
