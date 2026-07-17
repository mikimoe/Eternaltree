"""Generate Go route constants from routes.txt."""
import re
from pathlib import Path
from collections import defaultdict

IN  = Path(r"d:\Steam\steamapps\common\悠久之树\private_server_analysis\patcher\out\routes.txt")
OUT = Path(r"d:\Steam\steamapps\common\悠久之树\private_server_analysis\go-server\pomelo\routes_list.go")

ROUTE_RE = re.compile(r"^  ([a-z][a-zA-Z0-9]*)\.([a-zA-Z][a-zA-Z0-9]*Handler)\.([a-zA-Z][a-zA-Z0-9]*)$")

def main():
    routes = []
    push_events = []
    in_push = False
    for line in IN.read_text(encoding="utf-8").splitlines():
        if "Push Event Candidates" in line:
            in_push = True
            continue
        if in_push:
            stripped = line.strip()
            if stripped and not stripped.startswith("---") and not stripped.startswith("==="):
                push_events.append(stripped)
            continue
        m = ROUTE_RE.match(line)
        if m:
            routes.append((m.group(1), m.group(2), m.group(3), line.strip()))

    grouped = defaultdict(list)
    for domain, handler, method, full in routes:
        grouped[domain].append((handler, method, full))

    lines = []
    lines.append("package pomelo")
    lines.append("")
    lines.append("// Auto-generated from static extraction of hot-update DLLs.")
    lines.append("// 303 handler routes + push events. Do not edit manually.")
    lines.append("")
    lines.append("const (")
    for domain in sorted(grouped.keys()):
        lines.append(f"\t// {domain} domain ({len(grouped[domain])} routes)")
        for handler, method, full in grouped[domain]:
            const_name = f"R_{domain}_{handler.replace('Handler','')}_{method}"
            const_name = const_name.replace("ExHandler", "Ex")
            lines.append(f'\t{const_name} = "{full}"')
        lines.append("")
    lines.append(")")

    lines.append("")
    lines.append("// AllRoutes is the complete list of known Pomelo routes.")
    lines.append("var AllRoutes = []string{")
    for domain in sorted(grouped.keys()):
        for _, _, full in grouped[domain]:
            lines.append(f'\t"{full}",')
    lines.append("}")

    lines.append("")
    lines.append("// PushEvents is the list of known server-push event names (no Handler suffix).")
    lines.append("var PushEvents = []string{")
    for ev in sorted(set(push_events)):
        if not ev:
            continue
        skip_prefixes = ("address", "delay", "delegate", "deleteUser", "guild",
                         "new", "raidId", "setPos", "setting", "user")
        if any(ev.startswith(p) for p in skip_prefixes):
            continue
        if ev == "onDownloadProgressAction":
            continue
        lines.append(f'\t"{ev}",')
    lines.append("}")

    OUT.write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(f"Generated {len(routes)} routes + {len(push_events)} push events")
    print(f"Output: {OUT}")

if __name__ == "__main__":
    main()
