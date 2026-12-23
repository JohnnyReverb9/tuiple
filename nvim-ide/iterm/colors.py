"""Terminal colours for the "nvim IDE" iTerm2 profile.

    python3 colors.py terracotta   paint the profile in Terracotta (light mode)
    python3 colors.py off          back to the colours of the parent profile
    python3 colors.py export FILE  write Terracotta as an .itermcolors preset,
                                   for importing into any other profile

The profile is a dynamic one, written by install.sh: iTerm2 does not keep
changes made to it in its settings window, so the colours go into the
profile file, which iTerm2 reloads by itself — open windows repaint at once.
Only the light-mode colours are set ("Use separate colors for light and dark
mode" is on in the parent profile); dark mode keeps the parent's.

Terracotta is the palette of tuiple's terracotta accent and of Neovim's
terracotta scheme (nvim/colors/terracotta.lua): warm paper, clay accent.
"""

import json
import plistlib
import sys
from pathlib import Path

PROFILE = Path.home() / "Library/Application Support/iTerm2/DynamicProfiles/nvim-ide.json"

TERRACOTTA = {
    "Background Color": "#F4F1EB",
    "Foreground Color": "#1E1B17",
    "Bold Color": "#1E1B17",
    "Cursor Color": "#A4532F",
    "Cursor Text Color": "#F4F1EB",
    "Cursor Guide Color": "#ECE8E0",
    "Selection Color": "#E6D3C8",
    "Selected Text Color": "#1E1B17",
    "Link Color": "#2C5367",
    "Badge Color": "#A4532F",
    # ANSI: black, red, green, yellow, blue, magenta, cyan, white, then bright.
    "Ansi 0 Color": "#1E1B17",
    "Ansi 1 Color": "#A4532F",
    "Ansi 2 Color": "#4A6134",
    "Ansi 3 Color": "#7A5418",
    "Ansi 4 Color": "#2C5367",
    "Ansi 5 Color": "#7B3A60",
    "Ansi 6 Color": "#3E6B6B",
    "Ansi 7 Color": "#E9E4DB",
    "Ansi 8 Color": "#5C5248",
    "Ansi 9 Color": "#AC6142",
    "Ansi 10 Color": "#5E7A45",
    "Ansi 11 Color": "#9A6D25",
    "Ansi 12 Color": "#3D6C85",
    "Ansi 13 Color": "#97507A",
    "Ansi 14 Color": "#4F8484",
    "Ansi 15 Color": "#F4F1EB",
}

SUFFIX = " (Light)"


def color(hexcode):
    h = hexcode.lstrip("#")
    r, g, b = (int(h[i : i + 2], 16) / 255 for i in (0, 2, 4))
    return {
        "Red Component": r,
        "Green Component": g,
        "Blue Component": b,
        "Alpha Component": 1.0,
        "Color Space": "sRGB",
    }


def is_color_key(key):
    return key.endswith(SUFFIX) and key[: -len(SUFFIX)] in TERRACOTTA


def paint(scheme):
    if not PROFILE.exists():
        sys.exit(f"no profile at {PROFILE} — run nvim-ide/install.sh first")
    data = json.loads(PROFILE.read_text())
    for profile in data["Profiles"]:  # the shell's and the editor's look the same
        for key in [k for k in profile if is_color_key(k)]:
            del profile[key]
        if scheme:
            for key, value in scheme.items():
                profile[key + SUFFIX] = color(value)
    tmp = PROFILE.with_suffix(".tmp")
    tmp.write_text(json.dumps(data, indent=2, ensure_ascii=False) + "\n")
    tmp.replace(PROFILE)


def export(path):
    preset = {key: color(value) for key, value in TERRACOTTA.items()}
    Path(path).write_bytes(plistlib.dumps(preset))


def main(args):
    if args[:1] == ["terracotta"]:
        paint(TERRACOTTA)
        print("'nvim IDE' profile: Terracotta (light mode)")
    elif args[:1] == ["off"]:
        paint(None)
        print("'nvim IDE' profile: the parent profile's colours")
    elif args[:1] == ["export"] and len(args) == 2:
        export(args[1])
        print(f"wrote {args[1]}")
    else:
        sys.exit(__doc__)


if __name__ == "__main__":
    main(sys.argv[1:])
