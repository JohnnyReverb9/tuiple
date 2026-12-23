#!/usr/bin/env python3
"""Double Shift for Search Everywhere, as in a JetBrains IDE.

A terminal never tells a program that a modifier key was pressed, but iTerm2
tells its own scripts. This one watches for two quick presses of Shift with
nothing in between and sends Cmd+Shift+P, which is what Neovim (nvim-ide) and
tuiple open their search with. In any other program it does nothing.

install.sh --double-shift puts it into iTerm2's AutoLaunch folder. It needs
Settings → General → Magic → Enable Python API, and starts with iTerm2.
"""

import time

GAP = 0.35  # seconds between the two presses
PROGRAMS = {"nvim", "tuiple"}
SEARCH_EVERYWHERE = "\x1b[112;10u"


class DoubleShift:
    """Told about every key event, says when a double Shift just happened."""

    def __init__(self):
        self.held = False  # Shift is down now, and nothing else has been
        self.first = None  # when the previous clean press ended

    def flags(self, modifiers, now):
        """A modifier went up or down; modifiers are those still held."""
        if modifiers == {"SHIFT"}:
            self.held = True
            return False
        if modifiers or not self.held:  # another modifier joined in
            self.held, self.first = False, None
            return False
        self.held = False
        if self.first is not None and now - self.first <= GAP:
            self.first = None
            return True
        self.first = now
        return False

    def key(self):
        """An ordinary key: Shift was held for a capital letter."""
        self.held, self.first = False, None


async def main(connection):
    import iterm2

    app = await iterm2.async_get_app(connection)
    double = DoubleShift()
    async with iterm2.KeystrokeMonitor(connection, advanced=True) as monitor:
        while True:
            stroke = await monitor.async_get()
            if stroke.action != iterm2.Keystroke.Action.FLAGS_CHANGED:
                if stroke.action == iterm2.Keystroke.Action.KEY_DOWN:
                    double.key()
                continue
            held = {m.name for m in stroke.modifiers} & {"SHIFT", "CONTROL", "OPTION", "COMMAND"}
            if not double.flags(held, time.monotonic()):
                continue
            window = app.current_terminal_window
            session = window and window.current_tab and window.current_tab.current_session
            if session and await session.async_get_variable("jobName") in PROGRAMS:
                await session.async_send_text(SEARCH_EVERYWHERE)


if __name__ == "__main__":
    import iterm2

    iterm2.run_forever(main)
