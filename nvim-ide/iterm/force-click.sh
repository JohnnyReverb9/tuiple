#!/usr/bin/env bash
# A hard press on the trackpad goes to the declaration in Neovim.
#
#   ./force-click.sh         add it to iTerm2 (Settings -> Pointer -> Bindings)
#   ./force-click.sh --off   take it out again
#
# iTerm2 keeps pointer bindings for all profiles together, so this is a setting
# of the app and not of the "nvim IDE" profile. Everywhere but in Neovim the
# press does nothing, instead of iTerm2's Quick Look.
set -euo pipefail

DOMAIN="${ITERM_DOMAIN:-com.googlecode.iterm2}"
PRESS="Gesture,ForceTouchSingleClick,,"

python3 - "$DOMAIN" "$PRESS" "${1:-}" <<'PY'
import plistlib
import subprocess
import sys

domain, press, mode = sys.argv[1:4]
raw = subprocess.run(["defaults", "export", domain, "-"], capture_output=True, check=True).stdout
actions = plistlib.loads(raw).get("PointerActions")
if not actions:
    # Without the key iTerm2 uses its built-in list, which one entry would replace.
    sys.exit("iTerm2 has no pointer bindings saved; open Settings -> Pointer -> Bindings once")
ours = {"Action": "kSendEscapeSequencePointerAction", "Argument": "[23;5~"}
if mode == "--off":
    if actions.get(press, {}).get("Argument") == ours["Argument"]:
        del actions[press]
elif press in actions and actions[press] != ours:
    sys.exit("The hard press is already bound to something else in iTerm2; left as it is")
else:
    actions[press] = ours
value = plistlib.dumps(actions, fmt=plistlib.FMT_XML).decode()
value = value[value.index("<dict>") : value.rindex("</plist>")]
subprocess.run(["defaults", "write", domain, "PointerActions", value], check=True)
print("removed" if mode == "--off" else "added: press hard on a name to go to its declaration")
PY
