import assert from "node:assert/strict";
import { test } from "node:test";

import worker, { compareVersions } from "../src/worker.js";

// A fake of the R2 bucket binding: get and list, as the Worker uses them.
function bucket(objects) {
  return {
    async get(key) {
      if (!(key in objects)) return null;
      const body = objects[key];
      return {
        body: new Response(body).body,
        async text() {
          return body;
        },
        async json() {
          return JSON.parse(body);
        },
        writeHttpMetadata(headers) {
          if (key.endsWith(".zip")) headers.set("content-type", "application/zip");
        },
      };
    },
    async head(key) {
      return key in objects ? { key } : null;
    },
    async list({ prefix, delimiter, cursor }) {
      const keys = Object.keys(objects).filter((k) => k.startsWith(prefix)).sort();
      const prefixes = new Set();
      const listed = [];
      for (const k of keys) {
        const rest = k.slice(prefix.length);
        const cut = delimiter ? rest.indexOf(delimiter) : -1;
        if (cut >= 0) prefixes.add(prefix + rest.slice(0, cut + 1));
        else listed.push({ key: k });
      }
      // Two pages when there is more than one entry, so the Worker has to
      // follow the cursor.
      const all = [...prefixes];
      if (cursor) return { delimitedPrefixes: all.slice(1), objects: listed.slice(1), truncated: false };
      if (all.length > 1 || listed.length > 1) {
        return { delimitedPrefixes: all.slice(0, 1), objects: listed.slice(0, 1), truncated: true, cursor: "next" };
      }
      return { delimitedPrefixes: all, objects: listed, truncated: false };
    },
  };
}

function release(version, platforms = [["linux", "amd64"], ["darwin", "arm64"]]) {
  return JSON.stringify({
    version,
    protocols: ["6.0"],
    platforms: platforms.map(([os, arch]) => ({
      os,
      arch,
      filename: `terraform-provider-uru_${version}_${os}_${arch}.zip`,
      shasum: `sum-${os}-${arch}`,
    })),
    shasums: `terraform-provider-uru_${version}_SHA256SUMS`,
    shasums_signature: `terraform-provider-uru_${version}_SHA256SUMS.sig`,
    signing_keys: { gpg_public_keys: [{ key_id: "ABCDEF0123456789", ascii_armor: "-----BEGIN PGP PUBLIC KEY BLOCK-----" }] },
  });
}

const p = "providers/metallo/uru";
const objects = {
  [`${p}/0.5.0/release.json`]: release("0.5.0", [["linux", "amd64"]]),
  [`${p}/0.6.0-rc.1/release.json`]: release("0.6.0-rc.1"),
  [`${p}/0.6.0/release.json`]: release("0.6.0"),
  [`${p}/0.6.0/terraform-provider-uru_0.6.0_linux_amd64.zip`]: "zip bytes",
  [`${p}/0.6.0/docs/index.md`]: "---\npage_title: uru\n---\n\n# uru Provider\n\nSigns in.",
  [`${p}/0.6.0/docs/data-sources/version.md`]: "# uru_version\n\nThe version.",
  [`${p}/0.6.0/docs/resources/vm.md`]: "# uru_vm\n\nA VM.",
  [`${p}/0.6.0/docs/resources/network.md`]: "# uru_network\n\nA network.",
  [`${p}/0.7.0-rc.1/release.json`]: release("0.7.0-rc.1"),
  [`${p}/0.7.0-rc.1/docs/index.md`]: "# uru Provider rc",
  // A version whose files are uploaded but whose release.json is not yet.
  [`${p}/0.8.0/terraform-provider-uru_0.8.0_linux_amd64.zip`]: "partial",
};

async function get(path, objs = objects) {
  return worker.fetch(new Request(`https://registry.metallo.systems${path}`), { REGISTRY: bucket(objs) });
}

test("the root redirects to the latest docs", async () => {
  const res = await get("/");
  assert.equal(res.status, 302);
  assert.equal(res.headers.get("location"), "https://registry.metallo.systems/uru/latest/docs");
});

test("service discovery names the providers API", async () => {
  const res = await get("/.well-known/terraform.json");
  assert.equal(res.status, 200);
  assert.deepEqual(await res.json(), { "providers.v1": "/v1/providers/" });
});

test("versions lists every release that has its release.json, in version order, with its platforms", async () => {
  const res = await get("/v1/providers/metallo/uru/versions");
  assert.equal(res.status, 200);
  assert.match(res.headers.get("content-type"), /^application\/json/);
  const body = await res.json();
  assert.deepEqual(
    body.versions.map((v) => v.version),
    ["0.5.0", "0.6.0-rc.1", "0.6.0", "0.7.0-rc.1"],
  );
  assert.deepEqual(body.versions[0], { version: "0.5.0", protocols: ["6.0"], platforms: [{ os: "linux", arch: "amd64" }] });
});

test("versions of an unknown provider is 404", async () => {
  const res = await get("/v1/providers/metallo/nope/versions");
  assert.equal(res.status, 404);
  assert.deepEqual(await res.json(), { errors: ["Not Found"] });
});

test("download answers one platform of one version with absolute URLs and the signing key", async () => {
  const res = await get("/v1/providers/metallo/uru/0.6.0/download/linux/amd64");
  assert.equal(res.status, 200);
  const files = "https://registry.metallo.systems/v1/providers/metallo/uru/0.6.0/files/";
  assert.deepEqual(await res.json(), {
    protocols: ["6.0"],
    os: "linux",
    arch: "amd64",
    filename: "terraform-provider-uru_0.6.0_linux_amd64.zip",
    download_url: `${files}terraform-provider-uru_0.6.0_linux_amd64.zip`,
    shasums_url: `${files}terraform-provider-uru_0.6.0_SHA256SUMS`,
    shasums_signature_url: `${files}terraform-provider-uru_0.6.0_SHA256SUMS.sig`,
    shasum: "sum-linux-amd64",
    signing_keys: { gpg_public_keys: [{ key_id: "ABCDEF0123456789", ascii_armor: "-----BEGIN PGP PUBLIC KEY BLOCK-----" }] },
  });
});

test("download of a platform the version lacks is 404", async () => {
  assert.equal((await get("/v1/providers/metallo/uru/0.5.0/download/darwin/arm64")).status, 404);
});

test("download of a version without its release.json is 404", async () => {
  assert.equal((await get("/v1/providers/metallo/uru/0.8.0/download/linux/amd64")).status, 404);
});

test("files are served from the bucket with their metadata", async () => {
  const res = await get("/v1/providers/metallo/uru/0.6.0/files/terraform-provider-uru_0.6.0_linux_amd64.zip");
  assert.equal(res.status, 200);
  assert.equal(res.headers.get("content-type"), "application/zip");
  assert.equal(await res.text(), "zip bytes");
});

test("a missing file is 404", async () => {
  assert.equal((await get("/v1/providers/metallo/uru/0.6.0/files/nope.zip")).status, 404);
});

test("a file path never reaches outside its version", async () => {
  const res = await get("/v1/providers/metallo/uru/0.6.0/files/..%2F0.5.0%2Frelease.json");
  assert.equal(res.status, 404);
});

test("latest docs are the newest final release's, rendered with links to every page", async () => {
  const res = await get("/uru/latest/docs");
  assert.equal(res.status, 200);
  assert.match(res.headers.get("content-type"), /^text\/html/);
  const html = await res.text();
  assert.match(html, /<h1[^>]*>uru Provider<\/h1>/);
  assert.match(html, /<p>Signs in.<\/p>/);
  assert.doesNotMatch(html, /page_title/);
  assert.match(html, /<a href="\/uru\/0.6.0\/docs\/data-sources\/version"[^>]*>uru_version<\/a>/);
  assert.match(html, /<title>Provider \| uru 0.6.0<\/title>/);
});

// The hrefs of the page list, in the order the page draws them.
function navLinks(html) {
  const nav = html.match(/<nav[^>]*>([\s\S]*?)<\/nav>/)[1];
  return [...nav.matchAll(/<a href="([^"]*)"/g)].map((m) => m[1]);
}

test("docs are styled by the stylesheet the Worker serves", async () => {
  const html = await (await get("/uru/0.6.0/docs")).text();
  assert.match(html, /<link rel="stylesheet" href="\/assets\/docs.css">/);
  assert.match(html, /<link rel="icon" href="\/assets\/favicon.svg"/);
});

test("the page list starts with the provider, then resources, then data sources, each group in name order", async () => {
  const html = await (await get("/uru/0.6.0/docs/resources/vm")).text();
  assert.deepEqual(navLinks(html), [
    "/uru/0.6.0/docs",
    "/uru/0.6.0/docs/resources/network",
    "/uru/0.6.0/docs/resources/vm",
    "/uru/0.6.0/docs/data-sources/version",
  ]);
  assert.match(html, />Resources</);
  assert.match(html, />Data Sources</);
});

test("the page list marks the page shown, and only that one", async () => {
  const html = (await (await get("/uru/0.6.0/docs/resources/vm")).text()).match(/<nav[^>]*>[\s\S]*?<\/nav>/)[0];
  assert.deepEqual([...html.matchAll(/<a href="([^"]*)"[^>]*aria-current="page"/g)].map((m) => m[1]), [
    "/uru/0.6.0/docs/resources/vm",
  ]);
});

test("a page shows its version and says when it is the latest", async () => {
  const html = await (await get("/uru/0.6.0/docs")).text();
  assert.match(html, />0.6.0</);
  assert.match(html, />latest</);
});

test("another version's page links to the latest docs", async () => {
  const html = await (await get("/uru/0.7.0-rc.1/docs")).text();
  assert.match(html, />0.7.0-rc.1</);
  assert.doesNotMatch(html.replace(/<details[\s\S]*?<\/details>/, ""), />latest</);
  assert.match(html, /<a href="\/uru\/latest\/docs"[^>]*>[^<]*latest version/i);
});

test("page names from the bucket are escaped", async () => {
  const evil = '<img src=x onerror="alert(1)">';
  const objs = {
    [`${p}/0.6.0/release.json`]: release("0.6.0"),
    [`${p}/0.6.0/docs/index.md`]: "# uru Provider",
    [`${p}/0.6.0/docs/resources/${evil}.md`]: "# evil",
  };
  const html = await (await get("/uru/0.6.0/docs", objs)).text();
  assert.doesNotMatch(html, /<img/);
  assert.match(html, /uru_&lt;img src=x onerror=&quot;alert\(1\)&quot;&gt;/);
  assert.ok(navLinks(html).includes(`/uru/0.6.0/docs/resources/${encodeURIComponent(evil)}`));
});

test("docs of one page of one version", async () => {
  const html = await (await get("/uru/0.6.0/docs/data-sources/version")).text();
  assert.match(html, /<h1[^>]*>uru_version<\/h1>/);
});

test("latest docs fall back to the newest release candidate when no final exists", async () => {
  const only = { [`${p}/0.7.0-rc.1/release.json`]: release("0.7.0-rc.1"), [`${p}/0.7.0-rc.1/docs/index.md`]: "# rc docs" };
  const html = await (await get("/uru/latest/docs", only)).text();
  assert.match(html, /rc docs/);
});

test("docs of an unknown page or provider are 404", async () => {
  assert.equal((await get("/uru/0.6.0/docs/resources/nope")).status, 404);
  assert.equal((await get("/nope/latest/docs")).status, 404);
});

test("anything else is 404, and only GET and HEAD are served", async () => {
  assert.equal((await get("/nothing")).status, 404);
  const res = await worker.fetch(new Request("https://registry.metallo.systems/.well-known/terraform.json", { method: "POST" }), {
    REGISTRY: bucket(objects),
  });
  assert.equal(res.status, 405);
});

test("versions sort by number, a release candidate below its final", () => {
  const sorted = ["0.10.0", "0.6.0", "0.6.0-rc.10", "0.6.0-rc.2", "1.0.0-rc.1", "0.9.1"].sort(compareVersions);
  assert.deepEqual(sorted, ["0.6.0-rc.2", "0.6.0-rc.10", "0.6.0", "0.9.1", "0.10.0", "1.0.0-rc.1"]);
});

test("a malformed escape in the path is 404, not an error", async () => {
  const res = await get("/v1/providers/%E0/uru/versions");
  assert.equal(res.status, 404);
  assert.deepEqual(await res.json(), { errors: ["Not Found"] });
});

test("the theme follows the design system's runtime: dark unless uru-theme says light", async () => {
  const html = await (await get("/uru/0.6.0/docs")).text();
  const head = html.match(/<head>([\s\S]*?)<\/head>/)[1];
  assert.match(head, /localStorage\.getItem\('uru-theme'\) !== 'light'/);
  assert.match(head, /classList\.add\('dark'\)/);
  assert.doesNotMatch(html, /matchMedia/);
});

test("the phone menu toggle shows its focus, is no tab stop at desktop width, and opens the page list", async () => {
  const html = await (await get("/uru/0.6.0/docs")).text();
  const toggle = html.match(/<input type="checkbox" id="docs-nav" class="([^"]*)">\s*<label for="docs-nav" class="([^"]*)"/);
  assert.ok(toggle, "the checkbox sits directly before its label");
  assert.ok(toggle[1].split(" ").includes("md:hidden"));
  assert.ok(toggle[2].split(" ").includes("peer-focus-visible:ring-2"));
  assert.ok(toggle[2].split(" ").includes("peer-focus-visible:ring-ring"));
  assert.match(html, /<body class="[^"]*\bgroup\b/);
  const nav = html.match(/<nav aria-label="Pages" class="([^"]*)"/)[1].split(" ");
  assert.ok(nav.includes("group-has-[#docs-nav:checked]:block"));
  assert.ok(!nav.some((c) => c.startsWith("peer-checked")));
});

// The version picker's items, in the order it draws them: each one's href, its
// text, whether it is marked current and whether it says latest.
function versionItems(html) {
  const menu = html.match(/<details id="docs-versions"[^>]*>([\s\S]*?)<\/details>/);
  assert.ok(menu, "the page has a version picker");
  return [...menu[1].matchAll(/<a href="([^"]*)"([^>]*)>([\s\S]*?)<\/a>/g)].map(([, href, attrs, inner]) => ({
    href,
    version: inner.match(/<span class="[^"]*font-mono[^"]*">([^<]*)<\/span>/)[1],
    current: attrs.includes('aria-current="page"'),
    latest: />latest</.test(inner),
  }));
}

test("the version picker lists every released version, newest first, a release candidate below its final", async () => {
  const objs = {};
  for (const v of ["0.5.0", "0.6.0", "0.6.1-rc.1", "0.6.1", "0.6.2-rc.1", "0.6.2-rc.2", "0.7.0-rc.1"]) {
    objs[`${p}/${v}/release.json`] = release(v);
    objs[`${p}/${v}/docs/index.md`] = `# ${v}`;
  }
  objs[`${p}/0.9.0/docs/index.md`] = "# not released yet";
  const html = await (await get("/uru/0.6.0/docs", objs)).text();
  assert.deepEqual(
    versionItems(html).map((i) => i.version),
    ["0.7.0-rc.1", "0.6.2-rc.2", "0.6.2-rc.1", "0.6.1", "0.6.1-rc.1", "0.6.0", "0.5.0"],
  );
});

test("the version picker marks the version shown and the latest one", async () => {
  const objs = { ...objects, [`${p}/0.5.0/docs/index.md`]: "# 0.5" };
  const items = versionItems(await (await get("/uru/0.5.0/docs", objs)).text());
  assert.deepEqual(items.filter((i) => i.current).map((i) => i.version), ["0.5.0"]);
  assert.deepEqual(items.filter((i) => i.latest).map((i) => i.version), ["0.6.0"]);
});

test("the version picker of the latest docs marks the newest final release as shown", async () => {
  const items = versionItems(await (await get("/uru/latest/docs")).text());
  assert.deepEqual(items.filter((i) => i.current).map((i) => i.version), ["0.6.0"]);
});

test("the version picker keeps the page shown, or links a version's index when it lacks that page", async () => {
  const objs = { ...objects, [`${p}/0.5.0/docs/index.md`]: "# 0.5", [`${p}/0.5.0/docs/resources/vm.md`]: "# 0.5 vm" };
  const items = versionItems(await (await get("/uru/0.6.0/docs/resources/vm", objs)).text());
  assert.deepEqual(
    items.map((i) => i.href),
    ["/uru/0.7.0-rc.1/docs", "/uru/0.6.0/docs/resources/vm", "/uru/0.6.0-rc.1/docs", "/uru/0.5.0/docs/resources/vm"],
  );
});

test("the version picker escapes version strings", async () => {
  const evil = '1.0.0-rc.1"><img src=x onerror=alert(1)>';
  const objs = {
    [`${p}/0.6.0/release.json`]: release("0.6.0"),
    [`${p}/0.6.0/docs/index.md`]: "# uru Provider",
    [`${p}/${evil}/release.json`]: release(evil),
  };
  const html = await (await get("/uru/0.6.0/docs", objs)).text();
  assert.doesNotMatch(html, /<img/);
  const item = versionItems(html).find((i) => i.version !== "0.6.0");
  assert.equal(item.version, "1.0.0-rc.1&quot;&gt;&lt;img src=x onerror=alert(1)&gt;");
  assert.equal(item.href, `/uru/${encodeURIComponent(evil)}/docs`);
});

test("the version picker opens from a labelled button with a focus ring, and Escape closes it", async () => {
  const html = await (await get("/uru/0.6.0/docs")).text();
  const summary = html.match(/<summary([^>]*)>([\s\S]*?)<\/summary>/);
  assert.ok(summary, "the picker opens from a summary");
  assert.match(summary[1], /aria-label="Version 0\.6\.0, choose another"/);
  assert.match(summary[1], /focus-visible:ring-3/);
  assert.match(summary[2], /<svg[^>]*aria-hidden="true"/);
  assert.match(html, /<script>[^<]*'Escape'[^<]*<\/script>\s*<\/body>/);
  assert.match(html, /<script>[^<]*'focusout'[^<]*relatedTarget[^<]*<\/script>\s*<\/body>/);
});

test("at phone width the header cuts the title short rather than scroll sideways, and leaves the latest marker to the picker", async () => {
  for (const path of ["/uru/0.6.0/docs", "/uru/0.7.0-rc.1/docs"]) {
    const header = (await (await get(path)).text()).match(/<header[^>]*>([\s\S]*?)<\/header>/)[1];
    const title = header.match(/<a href="\/uru\/latest\/docs" class="([^"]*)">Uru Terraform Provider</)[1].split(" ");
    assert.ok(title.includes("min-w-0") && title.includes("truncate"));
    const status = header.replace(/<details[\s\S]*?<\/details>/, "").match(/<(?:span|a) [^>]*class="([^"]*)"[^>]*>(?:latest|Go to the latest version)</)[1].split(" ");
    assert.ok(status.includes("hidden") && status.includes("sm:inline-flex"), path);
  }
});

test("a version picker item reads as its version, a space, then its marker", async () => {
  const menu = (await (await get("/uru/0.6.0/docs")).text()).match(/<details id="docs-versions"[^>]*>([\s\S]*?)<\/details>/)[1];
  const item = menu.match(/<a href="\/uru\/0.6.0\/docs"[^>]*>([\s\S]*?)<\/a>/)[1];
  assert.equal(item.replace(/<[^>]*>/g, ""), "0.6.0 latest");
  assert.match(item, /<svg[^>]*class="size-3\.5"/);
});
