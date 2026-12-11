#!/usr/bin/env python3
"""Fork the tsnet dependency closure into this module.

Usage:
    python3 tools/fork.py [--upstream PATH] [--dry-run]

The upstream checkout defaults to .upstream/tailscale. Only non-test Go
sources, assembly/C sources and go:embed files are copied. Every
'tailscale.com/X' import is rewritten to
'github.com/cxykevin/tslite/internal/X' (the root tsnet package becomes the
module root package 'tslite').
"""

import argparse
import glob
import os
import re
import shlex
import shutil
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
MODULE = "github.com/cxykevin/tslite"
UPSTREAM_DEFAULT = os.path.join(ROOT, ".upstream", "tailscale")

SOURCE_EXTS = (".go", ".s", ".S", ".c", ".cc", ".cpp", ".h")

IMPORT_RE = re.compile(r'"tailscale\.com(?:/([^"]*))?"')


def go_list(upstream):
    """Return the union of the dependency closure for the platforms we keep.

    A single GOOS closure is not enough: we copy every platform-specific
    source file, so imports that only exist on Windows/macOS must be forked
    too, otherwise `go mod tidy` (which considers all platforms) fails.
    """
    found = {}
    for goos in ("linux", "darwin", "windows"):
        env = dict(os.environ)
        env.setdefault("GOTOOLCHAIN", "local")
        env["GOOS"] = goos
        try:
            out = subprocess.check_output(
                [
                    "go", "list", "-deps", "-e",
                    "-f", "{{.ImportPath}}|{{.Dir}}|{{join .EmbedFiles \" \"}}",
                    "./tsnet",
                ],
                cwd=upstream,
                env=env,
                text=True,
                stderr=subprocess.DEVNULL,
            )
        except subprocess.CalledProcessError as err:
            print("warning: go list GOOS=%s failed: %s" % (goos, err))
            continue
        for line in out.splitlines():
            parts = line.split("|")
            if len(parts) < 2 or not parts[0].startswith("tailscale.com/"):
                continue
            embeds = parts[2].split() if len(parts) > 2 else []
            found[parts[0]] = (parts[0], parts[1], embeds)
    return list(found.values())


def scan_imports(dirpath):
    """Return tailscale.com imports from every non-test .go file in dirpath.

    This deliberately ignores build tags: we copy platform- and tag-specific
    files too, so their imports must be forked as well.
    """
    found = set()
    try:
        names = os.listdir(dirpath)
    except OSError:
        return found
    for name in names:
        if not name.endswith(".go") or name.endswith("_test.go"):
            continue
        try:
            src = open(os.path.join(dirpath, name), encoding="utf-8").read()
        except (OSError, UnicodeDecodeError):
            continue
        for m in IMPORT_RE.finditer(src):
            dep = "tailscale.com"
            if m.group(1):
                dep += "/" + m.group(1)
            found.add(dep)
    return found


def remap_internal(rel):
    """Rename a nested upstream internal/ path to tsinternal/.

    Go's internal-package rule only allows imports from the tree rooted at the
    parent of "internal". The root tslite package lives above internal/, so a
    forked path like internal/internal/client/tailscale would not be importable
    from it. Upstream has this shape for tailscale.com/internal/...; rename the
    nested element to tsinternal/ to keep the fork self-contained and legal.
    """
    if rel == "internal" or rel.startswith("internal/"):
        return "tsinternal" + rel[len("internal"):]
    return rel


def dest_for(pkg):
    if pkg == "tailscale.com/tsnet":
        return ROOT
    rel = pkg[len("tailscale.com/"):]
    return os.path.join(ROOT, "internal", *remap_internal(rel).split("/"))


def rewrite_imports(path, pkg):
    try:
        src = open(path, encoding="utf-8").read()
    except UnicodeDecodeError:
        return

    def repl(m):
        target = m.group(1)
        if not target:
            # The bare "tailscale.com" package only supplies version.txt
            # metadata. Replace it with the local tailscaleroot package so the
            # fork does not depend on the upstream module.
            return '"%s/internal/tailscaleroot"' % MODULE
        if target == "tsnet":
            return '"%s"' % MODULE
        return '"%s/internal/%s"' % (MODULE, remap_internal(target))

    lines = src.splitlines(keepends=True)
    in_block = False
    changed = False
    for i, line in enumerate(lines):
        stripped = line.strip()
        if stripped.startswith("import ("):
            in_block = True
            continue
        if in_block and stripped == ")":
            in_block = False
            continue
        if (in_block or stripped.startswith("import ")) and '"tailscale.com' in line:
            new = IMPORT_RE.sub(repl, line)
            if new != line:
                lines[i] = new
                changed = True

    if pkg == "tailscale.com/tsnet" and path.endswith(".go"):
        for i, line in enumerate(lines):
            if line.strip() == "package tsnet":
                lines[i] = line.replace("package tsnet", "package tslite")
                changed = True
                break

    if changed:
        open(path, "w", encoding="utf-8").write("".join(lines))


def should_copy(name):
    if name.endswith("_test.go"):
        return False
    return name.endswith(SOURCE_EXTS)


EMBED_RE = re.compile(r"(?m)^//go:embed[ \t]+(.+)$")


def copy_embeds(src_dir, dst_dir):
    """Copy files referenced by //go:embed directives, including globs."""
    copied = 0
    for name in os.listdir(src_dir):
        if not name.endswith(".go") or name.endswith("_test.go"):
            continue
        try:
            src = open(os.path.join(src_dir, name), encoding="utf-8").read()
        except (OSError, UnicodeDecodeError):
            continue
        for m in EMBED_RE.finditer(src):
            for pat in shlex.split(m.group(1)):
                if pat.startswith("all:"):
                    pat = pat[4:]
                for full in glob.glob(os.path.join(src_dir, pat)):
                    if os.path.isdir(full):
                        for root, _, files in os.walk(full):
                            for fn in files:
                                f = os.path.join(root, fn)
                                rel = os.path.relpath(f, src_dir)
                                dst = os.path.join(dst_dir, rel)
                                os.makedirs(os.path.dirname(dst), exist_ok=True)
                                shutil.copy2(f, dst)
                                copied += 1
                    elif os.path.isfile(full):
                        rel = os.path.relpath(full, src_dir)
                        dst = os.path.join(dst_dir, rel)
                        os.makedirs(os.path.dirname(dst), exist_ok=True)
                        shutil.copy2(full, dst)
                        copied += 1
    return copied


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--upstream", default=UPSTREAM_DEFAULT)
    ap.add_argument("--dry-run", action="store_true")
    args = ap.parse_args()
    upstream = os.path.abspath(args.upstream)
    if not os.path.isdir(upstream):
        sys.exit("upstream checkout not found: %s" % upstream)

    initial = go_list(upstream)
    pkgs_by_name = {p[0]: p for p in initial}

    # Recursively add packages referenced by tag- or platform-specific files
    # that the GOOS closures above did not visit.
    queue = list(pkgs_by_name.values())
    while queue:
        pkg, dirpath, _ = queue.pop()
        for dep in scan_imports(dirpath):
            if dep == "tailscale.com":
                # The local tailscaleroot package replaces upstream's root
                # package (it only provides version metadata).
                continue
            if dep in pkgs_by_name:
                continue
            rel = dep[len("tailscale.com/"):]
            depdir = os.path.join(upstream, *rel.split("/"))
            if not os.path.isdir(depdir):
                print("warning: missing package %s" % dep)
                continue
            pkgs_by_name[dep] = (dep, depdir, [])
            queue.append(pkgs_by_name[dep])

    pkgs = list(pkgs_by_name.values())
    print("forking %d packages from %s" % (len(pkgs), upstream))

    copied = 0
    for pkg, dirpath, embeds in pkgs:
        dest = dest_for(pkg)
        if not args.dry_run:
            os.makedirs(dest, exist_ok=True)

        for name in os.listdir(dirpath):
            src = os.path.join(dirpath, name)
            if not os.path.isfile(src) or not should_copy(name):
                continue
            dst = os.path.join(dest, name)
            if not args.dry_run:
                shutil.copy2(src, dst)
                rewrite_imports(dst, pkg)
            copied += 1

        if not args.dry_run:
            copied += copy_embeds(dirpath, dest)

        for rel in embeds:
            src = os.path.join(dirpath, rel)
            dst = os.path.join(dest, rel)
            if not os.path.isfile(src):
                # Generated at build time upstream; skip it. Any real
                # dependency will surface as a go:embed error at build time.
                continue
            if not args.dry_run:
                os.makedirs(os.path.dirname(dst), exist_ok=True)
                shutil.copy2(src, dst)
            copied += 1

    print("copied %d files (%s)" % (copied, "dry run" if args.dry_run else "written"))

    if args.dry_run:
        return

    # Reuse upstream module constraints so third-party versions match.
    gomod = open(os.path.join(upstream, "go.mod"), encoding="utf-8").read()
    gomod = gomod.replace("module tailscale.com", "module " + MODULE, 1)
    gomod = re.sub(r"^go\s+\S+$", "go 1.27.4", gomod, count=1, flags=re.M)
    open(os.path.join(ROOT, "go.mod"), "w", encoding="utf-8").write(gomod)
    print("wrote go.mod")


if __name__ == "__main__":
    main()
