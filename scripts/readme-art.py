#!/usr/bin/env python3
"""Generates the README's section cards in .github/assets/, in the same visual
language as banner-*.svg: 1280px-wide rounded card, Go-blue→pink gradient bar,
Geist/Geist Mono type. Every card comes in a -dark and a -light variant; the
README picks one with <picture> + prefers-color-scheme.

    python3 scripts/readme-art.py

Edit the content below and re-run; the SVGs are build output, don't hand-edit.
"""
import re
from pathlib import Path
from xml.sax.saxutils import escape

ROOT = Path(__file__).resolve().parent.parent
ASSETS = ROOT / ".github" / "assets"

SANS = "Geist, Inter, -apple-system, 'Segoe UI', Helvetica, Arial, sans-serif"
MONO = "'Geist Mono', ui-monospace, SFMono-Regular, Menlo, monospace"
W = 1280

THEMES = {
    "dark": dict(
        bg="#0b1220", panel="#111a2e", border="#1f2937", text="#f4f4f5",
        muted="#a1a1aa", dim="#71717a", kw="#5DC9E2", num="#F59E0B",
        str="#86efac", red="#f87171", green="#4ade80", amber="#fbbf24",
        on_grad="#0b1220", claude="#D97757",
    ),
    "light": dict(
        bg="#fafafa", panel="#ffffff", border="#e4e4e7", text="#18181b",
        muted="#52525b", dim="#a1a1aa", kw="#0284a8", num="#b45309",
        str="#15803d", red="#dc2626", green="#16a34a", amber="#b45309",
        on_grad="#ffffff", claude="#c4623f",
    ),
}


def gopher_png() -> str:
    """Reuse the gopher already embedded in the banner."""
    svg = (ASSETS / "banner-dark.svg").read_text()
    return re.search(r'href="(data:image/png;base64,[^"]+)"', svg).group(1)


def card(h: int, label: str, body: str, t: dict) -> str:
    return f"""<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 {W} {h}" width="{W}" height="{h}" role="img" aria-label="{escape(label)}">
  <defs>
    <linearGradient id="go" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0" stop-color="#5DC9E2"/>
      <stop offset="0.45" stop-color="#00ADD8"/>
      <stop offset="1" stop-color="#CE3262"/>
    </linearGradient>
    <clipPath id="r"><rect width="{W}" height="{h}" rx="24"/></clipPath>
  </defs>
  <g clip-path="url(#r)">
    <rect width="{W}" height="{h}" fill="{t['bg']}"/>
    <rect y="{h - 6}" width="{W}" height="6" fill="url(#go)"/>
    <rect x="0.5" y="0.5" width="{W - 1}" height="{h - 1}" rx="24" fill="none" stroke="{t['border']}"/>
{body}
  </g>
</svg>
"""


def text(x, y, s, t, *, size=22, color="text", font=MONO, weight=None,
         anchor=None, spacing=None, raw=False):
    attrs = [f'x="{x}"', f'y="{y}"', f'font-family="{font}"', f'font-size="{size}"']
    if weight:
        attrs.append(f'font-weight="{weight}"')
    if spacing:
        attrs.append(f'letter-spacing="{spacing}"')
    if anchor:
        attrs.append(f'text-anchor="{anchor}"')
    fill = "url(#go)" if color == "grad" else t.get(color, color)
    attrs.append(f'fill="{fill}"')
    return f'    <text {" ".join(attrs)} xml:space="preserve">{s if raw else escape(s)}</text>'


def spans(parts, t):
    """[(text, role), ...] -> tspans; role is a theme key."""
    return "".join(f'<tspan fill="{t[role]}">{escape(s)}</tspan>' for s, role in parts)


def kicker(s, t, y=88):
    return text(80, y, f"// {s}", t, size=22, color="muted")


def title(s, t, y=152, size=56, color="text"):
    return text(76, y, s, t, size=size, color=color, font=SANS, weight=700, spacing=-2)


def panel(x, y, w, h, t, label=None):
    out = f'    <rect x="{x}" y="{y}" width="{w}" height="{h}" rx="14" fill="{t["panel"]}" stroke="{t["border"]}"/>'
    if label:
        out += "\n" + text(x + 24, y + 34, label, t, size=16, color="dim")
    return out


def cursor(x, y, t, size=22):
    return (f'    <rect x="{x}" y="{y - size + 4}" width="{size * 0.55:.0f}" height="{size}" fill="{t["kw"]}">'
            f'<animate attributeName="opacity" values="1;1;0;0" keyTimes="0;0.5;0.5;1" dur="1.1s" repeatCount="indefinite"/></rect>')


# ── cards ─────────────────────────────────────────────────────────────────


def puzzle(t):
    code = [
        [("a", "text"), (" := ", "muted"), ("[]int", "kw"), ("{", "muted"), ("1", "num"), (", ", "muted"), ("2", "num"), (", ", "muted"), ("3", "num"), (", ", "muted"), ("4", "num"), ("}", "muted")],
        [("b", "text"), (" := ", "muted"), ("a", "text"), ("[:", "muted"), ("2", "num"), ("]", "muted")],
        [("b", "text"), (" = ", "muted"), ("append", "kw"), ("(b, ", "muted"), ("99", "num"), (")", "muted")],
        [("fmt", "text"), (".", "muted"), ("Println", "kw"), ("(a)", "muted")],
    ]
    body = [kicker("think you know go?", t), title("What does this print?", t)]
    body.append(panel(80, 196, 660, 196, t, "main.go"))
    for i, line in enumerate(code):
        y = 268 + i * 34
        body.append(text(104, y, str(i + 1), t, size=20, color="dim"))
        body.append(f'    <text x="140" y="{y}" font-family="{MONO}" font-size="24" xml:space="preserve">{spans(line, t)}</text>')
    body.append(panel(780, 196, 420, 196, t, "terminal"))
    body.append(f'    <text x="804" y="268" font-family="{MONO}" font-size="22" xml:space="preserve">{spans([("$ ", "kw"), ("go run main.go", "text")], t)}</text>')
    body.append(cursor(804, 306, t))
    body.append(text(804, 366, "answer below ↓", t, size=18, color="dim"))
    body.append(text(1200, 152, "?", t, size=120, color="grad", font=SANS, weight=700, anchor="end"))
    return card(440, "Think you know Go? What does this print?", "\n".join(body), t)


def features(t):
    tiles = [
        ("§", "Deep-dives, not summaries", ["theory.md explains the machinery:", "map buckets, interfaces, the scheduler."]),
        ("▶", "Run it in the browser", ["Edit any lesson and run it on the site.", "No Go install needed."]),
        ("✗", "Break it on purpose", ["90 predict → break → run challenges:", "deadlocks, typed nils, leaks."]),
        ("◆", "Flashcards & streaks", ["209 spaced-repetition cards and a", "GitHub-style streak to make it stick."]),
    ]
    body = [kicker("what's inside", t), title("Four ways to make it stick.", t, size=48, y=146)]
    for i, (glyph, head, lines) in enumerate(tiles):
        x = 80 + (i % 2) * 570
        y = 186 + (i // 2) * 160
        body.append(panel(x, y, 550, 140, t))
        body.append(f'    <circle cx="{x + 52}" cy="{y + 52}" r="26" fill="none" stroke="url(#go)" stroke-width="2.5"/>')
        body.append(text(x + 52, y + 61, glyph, t, size=24, color="kw", anchor="middle", weight=700))
        body.append(text(x + 100, y + 58, head, t, size=26, font=SANS, weight=700))
        for j, line in enumerate(lines):
            body.append(text(x + 100, y + 92 + j * 26, line, t, size=19, color="muted", font=SANS))
    return card(530, "What's inside: deep-dives, run in the browser, break-it challenges, flashcards", "\n".join(body), t)


def path(t):
    stages = [
        ("01", "Basics", 11, 11), ("02", "Intermediate", 14, 14),
        ("03", "Advanced", 5, 11), ("04", "Projects", 0, 4),
    ]
    xs = [200, 493, 787, 1080]
    body = [kicker("the path", t), title("From syntax to the runtime.", t, size=48, y=146)]
    ly = 232
    # a rect, not a <line>: gradients can't paint a zero-height bounding box
    body.append(f'    <rect x="{xs[0]}" y="{ly - 2}" width="{xs[2] - xs[0]}" height="4" fill="url(#go)"/>')
    body.append(f'    <line x1="{xs[2]}" y1="{ly}" x2="{xs[3]}" y2="{ly}" stroke="{t["dim"]}" stroke-width="3" stroke-dasharray="8 10"/>')
    for (num, name, done, total), x in zip(stages, xs):
        if done == total:
            body.append(f'    <circle cx="{x}" cy="{ly}" r="24" fill="url(#go)"/>')
            body.append(text(x, ly + 9, "✓", t, size=24, color="on_grad", anchor="middle", weight=700, font=SANS))
        elif done:
            body.append(f'    <circle cx="{x}" cy="{ly}" r="24" fill="{t["bg"]}" stroke="#00ADD8" stroke-width="4"/>')
            body.append(f'    <circle cx="{x}" cy="{ly}" r="9" fill="#00ADD8"><animate attributeName="r" values="7;11;7" dur="1.6s" repeatCount="indefinite"/></circle>')
        else:
            body.append(f'    <circle cx="{x}" cy="{ly}" r="24" fill="{t["bg"]}" stroke="{t["dim"]}" stroke-width="3" stroke-dasharray="6 6"/>')
        body.append(text(x, 296, num, t, size=18, color="dim", anchor="middle"))
        body.append(text(x, 332, name, t, size=28, anchor="middle", font=SANS, weight=700))
        bw = 200
        body.append(f'    <rect x="{x - bw // 2}" y="352" width="{bw}" height="8" rx="4" fill="{t["border"]}"/>')
        if done:
            body.append(f'    <rect x="{x - bw // 2}" y="352" width="{bw * done // total}" height="8" rx="4" fill="url(#go)"/>')
        label = f"{done} / {total} lessons" if done else "coming next"
        body.append(text(x, 392, label, t, size=18, color="muted" if done else "dim", anchor="middle"))
    return card(436, "The path: Basics 11/11, Intermediate 14/14, Advanced 5/11, Projects coming next", "\n".join(body), t)


def breakit(t):
    body = [
        text(80, 88, "// break it", t, size=22, color="amber"),
        title("Break it on purpose.", t),
        text(80, 196, "Every lesson ends with challenges: predict, change one line, run.", t, size=22, color="muted", font=SANS),
    ]
    body.append(panel(80, 236, 500, 170, t, "main.go"))
    body.append(f'    <text x="104" y="314" font-family="{MONO}" font-size="24" xml:space="preserve">{spans([("ch", "text"), (" := ", "muted"), ("make", "kw"), ("(", "muted"), ("chan int", "kw"), (")", "muted")], t)}</text>')
    body.append(f'    <text x="104" y="352" font-family="{MONO}" font-size="24" xml:space="preserve">{spans([("ch", "text"), (" <- ", "muted"), ("1", "num")], t)}</text>')
    body.append(text(240, 352, "// nobody listening", t, size=20, color="dim"))
    body.append(text(630, 336, "→", t, size=40, color="grad", font=SANS, anchor="middle", weight=700))
    body.append(panel(680, 236, 520, 170, t, "terminal"))
    body.append(f'    <text x="704" y="306" font-family="{MONO}" font-size="20" xml:space="preserve">{spans([("$ ", "kw"), ("go run main.go", "text")], t)}</text>')
    body.append(text(704, 340, "fatal error: all goroutines are", t, size=20, color="red"))
    body.append(text(704, 366, "asleep - deadlock!", t, size=20, color="red"))
    body.append(text(704, 392, "goroutine 1 [chan send]:", t, size=18, color="dim"))
    body.append(text(1200, 88, "90 challenges", t, size=22, color="amber", anchor="end"))
    return card(446, "Break it on purpose: 90 challenges, e.g. an unbuffered send that deadlocks", "\n".join(body), t)


def terminal(t):
    P = ("$ ", "kw")
    lines = [
        [P, ("git clone https://github.com/hikiuzrx/go-labs && cd go-labs", "text")],
        [P, ("cd 01-basics/06-arrays-and-slices && go run main.go", "text")],
        [("s2[1:4]: [20 30 40]", "muted")],
        [("len: 3 cap: 4", "muted")],
        [("s2 after slice mutation: [10 999 30 40 50]", "muted"), ("   ← aliasing!", "amber")],
        [("safe cap: 2", "muted")],
        [],
        [P, ("./scripts/check-lessons.sh", "text"), ("   # what CI runs", "dim")],
        [("✓ ", "green"), ("01-basics/01-hello-world", "muted")],
        [("✓ ", "green"), ("…", "dim")],
        [("✓ ", "green"), ("03-advanced/05-cgo", "muted")],
        [("29 passed, 0 failed", "green")],
    ]
    body = []
    for i, c in enumerate(["#ff5f57", "#febc2e", "#28c840"]):
        body.append(f'    <circle cx="{44 + i * 26}" cy="40" r="7" fill="{c}"/>')
    body.append(text(W // 2, 46, "go-labs — run it locally", t, size=16, color="dim", anchor="middle"))
    body.append(f'    <line x1="0" y1="78" x2="{W}" y2="78" stroke="{t["border"]}"/>')
    y = 0
    for i, line in enumerate(lines):
        y = 126 + i * 34
        if line:
            body.append(f'    <text x="44" y="{y}" font-family="{MONO}" font-size="22" xml:space="preserve">{spans(line, t)}</text>')
    y += 34
    body.append(f'    <text x="44" y="{y}" font-family="{MONO}" font-size="22" xml:space="preserve">{spans([P], t)}</text>')
    body.append(cursor(74, y, t))
    return card(y + 44, "Terminal: clone go-labs, run a lesson, run the lesson checker", "\n".join(body), t)


def cta(t, gopher):
    body = [
        f'    <image x="90" y="42" width="230" height="230" xlink:href="{gopher}">'
        '<animateTransform attributeName="transform" type="translate" values="0 0;0 -8;0 0" dur="3s" repeatCount="indefinite"/></image>',
        text(360, 92, "// ready?", t, size=22, color="muted"),
        text(356, 150, "Are you ready to become", t, size=48, font=SANS, weight=700, spacing=-1.5),
        text(356, 204, "a gopher?", t, size=48, color="grad", font=SANS, weight=700, spacing=-1.5),
        f'    <rect x="360" y="238" width="290" height="52" rx="12" fill="url(#go)"/>',
        text(505, 272, "Open the course →", t, size=22, color="on_grad", font=SANS, weight=700, anchor="middle"),
        text(676, 272, "go-labs-site.vercel.app", t, size=20, color="muted"),
    ]
    return card(326, "Are you ready to become a gopher? Open the course at go-labs-site.vercel.app", "\n".join(body), t)


# The Claude Code pixel mascot (same grid as the website's ClaudeCodeMascot).
MASCOT = [(2, 0, 13, 1), (2, 1, 2, 2), (5, 1, 7, 2), (13, 1, 2, 2), (0, 3, 17, 2),
          (2, 5, 13, 3), (3, 8, 1, 2), (5, 8, 1, 2), (11, 8, 1, 2), (13, 8, 1, 2)]


def mascot(x, y, cell, color):
    rects = "".join(
        f'<rect x="{x + rx * cell}" y="{y + ry * cell}" width="{w * cell}" height="{h * cell}"/>'
        for rx, ry, w, h in MASCOT
    )
    return (f'    <g fill="{color}" shape-rendering="crispEdges">{rects}'
            '<animateTransform attributeName="transform" type="translate" values="0 0;0 -6;0 0" dur="3s" repeatCount="indefinite"/></g>')


def skill(t, gopher):
    h = 510
    body = [
        mascot(1104, 34, 6, t["claude"]),
        # bottom-left corner, clear of the button (which ends at y=368)
        f'    <image x="22" y="{h - 118}" width="100" height="100" xlink:href="{gopher}">'
        '<animateTransform attributeName="transform" type="translate" values="0 0;0 -6;0 0" dur="3s" begin="-1.5s" repeatCount="indefinite"/></image>',
        text(80, 92, "// new · for claude code", t, size=22, color="claude"),
        text(76, 158, "Teach your AI", t, size=56, font=SANS, weight=700, spacing=-2),
        text(76, 222, "how Go works.", t, size=56, color="grad", font=SANS, weight=700, spacing=-2),
        text(80, 270, "Runtime internals, concurrency, performance and", t, size=20, color="muted", font=SANS),
        text(80, 298, "package guidance for Claude Code, plus 90 gotchas.", t, size=20, color="muted", font=SANS),
        f'    <rect x="80" y="318" width="236" height="50" rx="25" fill="{t["claude"]}"/>',
        text(198, 350, "Get the skill →", t, size=20, color="#ffffff", font=SANS, weight=700, anchor="middle"),
        panel(680, 120, 520, 300, t),
    ]
    lines = [
        [("> ", "dim"), ("fetch 200 urls, max 5 at a time", "text")],
        [],
        [("⏺ Skill(go-labs)", "claude")],
        [("  ⎿ references/concurrency.md", "dim")],
        [],
        [("g, ctx := errgroup.", "text"), ("WithContext", "kw"), ("(ctx)", "text")],
        [("g.", "text"), ("SetLimit", "kw"), ("(", "text"), ("5", "num"), (")", "text")],
        [("// bounded, cancels on first error", "dim")],
        [("✓ go vet · go test -race", "green")],
    ]
    for i, line in enumerate(lines):
        if line:
            body.append(f'    <text x="704" y="{160 + i * 30}" font-family="{MONO}" font-size="18" xml:space="preserve">{spans(line, t)}</text>')
    return card(h, "Teach your AI how Go works: the go-labs skill for Claude Code", "\n".join(body), t)


def main():
    gopher = gopher_png()
    cards = {
        "puzzle": puzzle, "features": features, "path": path,
        "breakit": breakit, "terminal": terminal,
        "cta": lambda t: cta(t, gopher),
        "skill": lambda t: skill(t, gopher),
    }
    for name, fn in cards.items():
        for theme, t in THEMES.items():
            out = ASSETS / f"{name}-{theme}.svg"
            out.write_text(fn(t))
            print("wrote", out.relative_to(ROOT))


if __name__ == "__main__":
    main()
