#!/usr/bin/env python3
"""Freeze the tslite default feature set into source.

Upstream gates optional features behind ``ts_omit_*`` build tags. tslite
targets exactly one feature set, so instead of asking every user to pass
``-tags`` we rewrite the generated buildfeatures pair:

  feature_X_enabled.go   //go:build !ts_omit_X   ->  //go:build ignore
  feature_X_disabled.go  //go:build  ts_omit_X   ->  //go:build !ignore

The result is that a plain ``go build`` produces the trimmed binary, while
`oauthkey` (and the other retained features) stay enabled.

Run after tools/fork.py, every time the upstream packages are refreshed.
"""

import glob
import os
import re
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
BF = os.path.join(ROOT, "internal", "feature", "buildfeatures")

# Features that are compiled out by default. Keep this list in sync with
# PLAN.md / UPSTREAM.md. OAuth (oauthkey) is intentionally NOT here.
OMIT = {
    "ace", "advertiseexitnode", "advertiseroutes", "appconnectors", "aws",
    "c2n", "captiveportal", "capture", "cliconndiag", "clientmetrics",
    "clientupdate", "cloud", "colorable", "completion",
    "completion_scripts", "dbus", "debug", "debugeventbus",
    "debugportmapper", "desktop_sessions", "doctor", "drive",
    "exitnodehealth", "favorites", "flashappliance", "health", "hujsonconf",
    "identityfederation", "iptables", "kube", "linkspeed", "linuxdnsfight",
    "logtail", "networkmanager", "osrouter", "outboundproxy",
    "peerapiclient", "peerapiserver", "portlist", "portmapper", "posture",
    "qrcodes", "relayserver", "remoteconfig", "resolved", "routecheck",
    "runtimemetrics", "sdnotify", "serve", "serviceclientprefs", "ssh",
    "synology", "syslog", "syspolicy", "systray", "taildrop", "tailnetlock",
    "tap", "tpm", "tundevstats", "unixsocketidentity", "useexitnode",
    "useproxy", "usermetrics", "useroutes", "wakeonlan", "webbrowser",
    "webclient",
}

TAG_RE = re.compile(r"^//go:build\s+!?ts_omit_([a-z0-9_]+)\s*$")


class Const:
    def __init__(self, val):
        self.val = val


class Var:
    def __init__(self, name):
        self.name = name


class Not:
    def __init__(self, x):
        self.x = x


class And:
    def __init__(self, a, b):
        self.a, self.b = a, b


class Or:
    def __init__(self, a, b):
        self.a, self.b = a, b


def tokenize(expr):
    out, i = [], 0
    while i < len(expr):
        c = expr[i]
        if c.isspace():
            i += 1
        elif expr.startswith("&&", i) or expr.startswith("||", i):
            out.append(expr[i:i + 2])
            i += 2
        elif c in "!()":
            out.append(c)
            i += 1
        else:
            j = i
            while j < len(expr) and (expr[j].isalnum() or expr[j] in "._/-"):
                j += 1
            out.append(expr[i:j])
            i = j
    return out


def parse(expr):
    toks = tokenize(expr)
    pos = 0

    def peek():
        return toks[pos] if pos < len(toks) else None

    def take():
        nonlocal pos
        t = peek()
        pos += 1
        return t

    def parse_or():
        node = parse_and()
        while peek() == "||":
            take()
            node = Or(node, parse_and())
        return node

    def parse_and():
        node = parse_unary()
        while peek() == "&&":
            take()
            node = And(node, parse_unary())
        return node

    def parse_unary():
        t = peek()
        if t == "!":
            take()
            return Not(parse_unary())
        if t == "(":
            take()
            node = parse_or()
            if peek() == ")":
                take()
            return node
        if t is None:
            return Const(True)
        take()
        return Var(t)

    return parse_or()


def simplify(node):
    if isinstance(node, Const):
        return node
    if isinstance(node, Var):
        if node.name.startswith("ts_omit_"):
            return Const(node.name[len("ts_omit_"):] in OMIT)
        return node
    if isinstance(node, Not):
        x = simplify(node.x)
        if isinstance(x, Const):
            return Const(not x.val)
        if isinstance(x, Not):
            return x.x
        return Not(x)
    if isinstance(node, And):
        a, b = simplify(node.a), simplify(node.b)
        if isinstance(a, Const) and not a.val:
            return Const(False)
        if isinstance(b, Const) and not b.val:
            return Const(False)
        if isinstance(a, Const):
            return b
        if isinstance(b, Const):
            return a
        return And(a, b)
    if isinstance(node, Or):
        a, b = simplify(node.a), simplify(node.b)
        if isinstance(a, Const) and a.val:
            return Const(True)
        if isinstance(b, Const) and b.val:
            return Const(True)
        if isinstance(a, Const):
            return b
        if isinstance(b, Const):
            return a
        return Or(a, b)
    return node


def render(node):
    if isinstance(node, Var):
        return node.name
    if isinstance(node, Not):
        inner = render(node.x)
        return "!" + (inner if isinstance(node.x, Var) else "(" + inner + ")")
    if isinstance(node, And):
        return render(node.a) + " && " + render(node.b)
    if isinstance(node, Or):
        return "(" + render(node.a) + " || " + render(node.b) + ")"
    return "true"


def rewrite(path, want_ignore=None):
    """Freeze ts_omit_* atoms in a file's build constraint.

    With want_ignore set, only rewrite the simple enabled/disabled pair form
    (used for buildfeatures). Otherwise parse and simplify the expression.
    """
    with open(path, encoding="utf-8") as f:
        lines = f.readlines()
    idx = None
    for i, line in enumerate(lines):
        if line.strip().startswith("//go:build "):
            idx = i
            break
    if idx is None:
        return False

    expr = lines[idx].strip()[len("//go:build "):]

    if want_ignore is not None:
        m = TAG_RE.match(lines[idx].strip())
        if not m:
            return False
        new = "//go:build ignore\n" if want_ignore else "//go:build !ignore\n"
        if lines[idx] == new:
            return False
        lines[idx] = new
    else:
        if "ts_omit_" not in expr:
            return False
        try:
            node = simplify(parse(expr))
        except Exception:
            print("warning: cannot parse build constraint in %s: %s" % (path, expr))
            return False
        if isinstance(node, Const):
            if node.val:
                # Constraint is always true: drop the go:build line and any
                # adjacent legacy +build lines.
                del lines[idx]
                while idx < len(lines) and (
                    lines[idx].strip() == "" or lines[idx].strip().startswith("// +build")
                ):
                    del lines[idx]
            else:
                lines[idx] = "//go:build ignore\n"
        else:
            lines[idx] = "//go:build " + render(node) + "\n"

    with open(path, "w", encoding="utf-8") as f:
        f.writelines(lines)
    return True


SKIP_DIRS = {".git", ".upstream", "bench", "tools", "examples"}


def main():
    if not os.path.isdir(BF):
        sys.exit("buildfeatures directory not found: %s" % BF)

    n = 0
    for base, dirs, files in os.walk(ROOT):
        rel = os.path.relpath(base, ROOT)
        if rel != "." and rel.split(os.sep)[0] in SKIP_DIRS:
            dirs[:] = []
            continue
        for name in files:
            if not name.endswith(".go") or name.endswith("_test.go"):
                continue
            try:
                if rewrite(os.path.join(base, name)):
                    n += 1
            except Exception as err:
                print("warning: %s: %s" % (os.path.join(base, name), err))

    print("froze %d Go files (%d features omitted)" % (n, len(OMIT)))


if __name__ == "__main__":
    main()
