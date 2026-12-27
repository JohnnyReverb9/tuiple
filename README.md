<h1 align="center">Tuiple</h1>

<p align="center">
  <img src="assets/logo.svg" width="128" alt="Tuiple logo" />
</p>

<p align="center">
  A three-panel file manager for the terminal, written in Go and built on
  <a href="https://github.com/charmbracelet/bubbletea">Bubble Tea</a>. Sidebar, file list,
  preview — it looks like a file manager, it opens instantly, and it stays out of
  the way.
</p>

<p align="center"><img alt="Platform" src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-A4532F" />&nbsp;<img alt="Go" src="https://img.shields.io/github/go-mod/go-version/JohnnyReverb9/tuiple?color=2C5367" />&nbsp;<img alt="License" src="https://img.shields.io/badge/license-MIT-4A6134" />&nbsp;<img alt="Latest release" src="https://img.shields.io/github/v/release/JohnnyReverb9/tuiple?color=7A5418" />&nbsp;<img alt="Built with Bubble Tea" src="https://img.shields.io/badge/built%20with-Bubble%20Tea-7B3A60" /></p>

---

<p align="center">
  <img src="assets/preview.png" width="860" alt="Tuiple in the terracotta accent: tabs, sidebar, a git-aware file list with Finder tags, and a code preview" />
</p>

> It is macOS-first on purpose: previews go through Quick Look, audio through
> `afplay`, deletion through Finder's Trash. Think of it as a Finder that lives in
> the terminal.

## Install

Go 1.26+.

```bash
go install github.com/JohnnyReverb9/tuiple@latest
```

Or from a clone, which also gets you the Makefile:

```bash
git clone https://github.com/JohnnyReverb9/tuiple.git
cd tuiple
mv Makefile_ex Makefile     # the tracked copy; your own Makefile stays local
make install                # builds to ~/.local/bin/tuiple
```

`make` alone builds `./tuiple` in place; `make install BIN=/usr/local/bin/tuiple`
puts it somewhere else. Then run `tuiple` or `tuiple /some/path`.

## Screenshots

<p align="center">
  <em>The same, after dark — Appearance set to dark, terracotta's warm night:</em>
</p>

<p align="center">
  <img src="assets/screenshots/dark.png" width="820" alt="Tuiple in dark terracotta" />
</p>

<p align="center">
  <em>Git, without leaving the files — <code>Ctrl+G</code> to stage, diff and commit:</em>
</p>

<p align="center">
  <img src="assets/screenshots/git.png" width="820" alt="Git panel: changes, diff and the commit message" />
</p>

<p align="center">
  <em>Branches like the JetBrains popup — <code>b</code>, with feature/ folders and recent branches first:</em>
</p>

<p align="center">
  <img src="assets/screenshots/branches.png" width="820" alt="Branches popup with folded feature branches" />
</p>

<p align="center">
  <em>What takes the space — <code>M</code> → Disk, measured in the background:</em>
</p>

<p align="center">
  <img src="assets/screenshots/disk.png" width="820" alt="System window, Disk page: folder sizes biggest first" />
</p>

<p align="center">
  <em>Settings, accent colours and appearance — <code>,</code>:</em>
</p>

<p align="center">
  <img src="assets/screenshots/settings.png" width="820" alt="Settings, Layout tab: accent colour, appearance" />
</p>

<p align="center">
  <em>Every shortcut, searchable — <code>?</code> then <code>/</code>:</em>
</p>

<p align="center">
  <img src="assets/screenshots/help.png" width="820" alt="Keyboard shortcuts screen with a search for tab" />
</p>

## What it does

Navigation is the usual arrow keys or `hjkl`, and `'` bookmarks the current
directory into the sidebar. `>` opens the folder under the cursor in place, as
a tree — its contents listed beneath it, indented — and `<` closes it again; a
click on a folder's arrow does the same.

`f` goes to a file by name and `F` finds text in files. Both search the whole
project — from the repository root when there is one — and neither holds up
the interface: the file list is read once in the background, text search runs
ripgrep after a pause in the typing (a plain walk stands in when ripgrep is not
installed), and a preview under the results shows the lines around the match.
Enter opens the result in the editor, at the matching line; Tab just shows it
in the list.

`Cmd+R` (or `Ctrl+R`) lists what the project knows how to run — Makefile targets,
`package.json` and `composer.json` scripts, the usual `go` and `cargo` verbs —
and runs the one you pick in the terminal. `I` is Finder's Get Info.

It has tabs, and they work the way Finder's do with the Cmd taken off the
shortcut: `t` opens one, `w` closes it, `{` and `}` step between them, a digit
jumps straight to that tab, `(` and `)` move it left or right — or drag it
along the strip with the mouse. Each tab keeps its own directory, cursor, marks,
sort order and history; `[` and `]` go back and forward through that history
the way a browser does. Set `files.start_dir` to `last` and the tabs you had
open come back the next time you start, each as you left it: the cursor on the
same file, the same sort, hidden files and folders opened in place.

`Cmd+Shift+A` (or `Ctrl+P`) opens the command palette — every action, with the key it is bound
to, narrowed as you type — so nothing has to be remembered before it can be
used. `e` lists recent files and places: what you opened, the projects and
bookmarks you went to on purpose.

The mouse does what it does in a file manager. A click selects, a second one
opens; the sidebar, the tabs, the breadcrumb segments and its back / forward
arrows are all clickable; a click on a column title sorts by that column. The
middle button is the browser's — it closes the tab it is on and opens the
folder it is on in a new one — and Alt-click marks a row. Popups take the
mouse too: tab titles switch tabs, a click picks a row and a double click
acts on it; in the git panel a click on a file's `[ ]` stages or unstages it,
and in the settings a click on a value changes it.

Files can be marked with `Space` and copied, moved or deleted in bulk. `E` opens
the marked names in your editor for a bulk rename — search and replace across
fifty files, save, done — and `z` / `Z` zip and unzip. Directory sizes are a
walk away with `s`. Every action goes on an undo stack (`u` / `U`) and into a
persistent log you can browse with `Y`. Undo never destroys anything: a created
or copied file it takes away goes to the Trash unless it is empty, and when a
name has been taken meanwhile the file comes back beside it under a free one. Deleting is reversible by default: files
wait out a countdown before they are really gone, or go to the macOS Trash if
you prefer — your choice in the settings.

The preview panel opens with a short info table — kind, size, dates,
permissions, git status, plus what only that kind of file has: line count and
line endings for text, dimensions for images, duration for video, pages for
PDFs, contents of zip archives, the interpreter of a script. Below it, it
renders text with per-extension colouring, images and video
thumbnails as Unicode half-blocks, PDF covers via Quick Look, and audio files as
a player with seeking and metadata. `chafa` gives you a full-quality image view,
`bookokrat` opens e-books, and `S` drops you into a full-screen shell in the
current directory and picks you back up when you exit.

`Cmd+J` (or `Option+F12`) opens a terminal under the files, as in an IDE: a real
one, with your shell, colours, the mouse, and full-screen programs such as
`nvim` or `htop` inside. It starts in the current directory and keeps running
while hidden, so a dev server or a test run can stay there while you browse.
Every tab has its own: switching tabs brings that tab's terminal, and the others
go on working. `Cmd+J` again hides it; `Cmd+Shift+J` (or `Ctrl+\`, or a click)
goes between the files and the terminal and leaves it on screen; every other key
goes to the shell. The wheel scrolls back, dragging the title changes the
height, `exit` closes it, and quitting asks first while something runs in it.

Inside a git repository the list gains status markers, the status bar shows the
branch, and `Cmd+9` (or `Ctrl+G`) opens a panel for staging, committing (`Ctrl+A` there amends the last
commit instead — its message comes back for editing), stashes, blame and
file history, with a JetBrains-style log: a coloured graph of every branch,
merges and forks drawn in place, branch and tag labels on their commits, and
`Enter` on a commit for checkout, merge, rebase, cherry-pick and friends. `b` handles branches — checkout (remote branches become
local tracking ones), create, rename, merge, rebase, track, push, pull — and,
on its other tabs, remotes (add, change URL, rename, remove, fetch, open in the
browser) and tags (create, delete, push). Like the JetBrains branches popup it
lists recent branches first, folds `feature/…` branches into folders, compares
any branch with the current one (`c`), and offers a smart checkout — stash,
switch, restore — when uncommitted changes are in the way. Pull (`p`, or `U`
to rebase) works like the IDE's Update Project: it fetches every remote first,
so branches others pushed are there to check out right away, and says how many
new branches and tags came in; `F` still fetches on its own. In between, the
remotes of the repository on screen are fetched quietly every 10 minutes
(`git.auto_fetch_minutes`), so `↓N` in the status bar shows what others pushed —
without prompts: a remote that needs a password or a locked SSH key is simply
skipped. Each branch shows how far it is ahead
of or behind its upstream, a half-done merge or rebase can be continued or
aborted from there, and outside a repository both panels offer `git init`.

Long jobs — copies, moves, archives, pushes, pulls, fetches — run in the
background. While one runs, the
right end of the status bar shows it with a spinner and git's own progress; for
a few seconds after, how it ended. `&` (or a click on that corner) opens the
list of background tasks with the output of each, and closing the window that
started one does not lose it. Git status itself is read in the background too,
so moving around a large repository never waits on git. A copy or an archive
can be stopped from that list (`x`), quitting while something runs asks first, and anything that ran longer than ten
seconds ends with a notification.

`Cmd+Shift+P` (or `Ctrl+K`) is Spotlight for the whole Mac: applications and tuiple's own actions
narrow as you type, files and folders anywhere in your home come from the
Spotlight index (milliseconds, nothing is read from disk), and a sum like
`2*(3+4)` is worked out — Enter copies it.

The list follows the disk on its own: a file added, removed or renamed in the
folder you look at (or one opened in place) shows up the moment it happens,
through kqueue on macOS and inotify on Linux, with a once-a-second check
where neither exists.

Icons come from a Nerd Font — a file-type icon per language and format, folder,
disk and Trash icons in the sidebar, icons in the tabs of every window. Set
`files.icon_style` to `simple` for plain symbols if your terminal font has no
Nerd Font glyphs.

Next to it, **Appearance** — auto (the terminal's background decides), light
or dark — picks the variant of every colour, here and in the apps below:
terracotta has a dark twin (warm umber night, paper-coloured text), the other
accents use tokyonight's moon style in Neovim and dark themes in bookokrat, and
the iTerm2 profile gets matching colours for macOS's light and dark mode.

The accent colour is a setting too (`,` → Layout → Accent color), with the
macOS choices — blue, purple, pink, red, orange, yellow, green, graphite — and
terracotta, a warm clay-on-paper palette that also warms the greys. It colours
folders, the current path, the cursor bar, frames, the tab strip and the status
bar and applies at once;
Neovim's `accent` colour scheme follows it (terracotta there is a full scheme,
ported from the Sublime Text one), and so does the terminal: with nvim-ide's
iTerm2 profile installed, tuiple writes the accent's colours into it — the
paper background for terracotta, the cursor and selection for the others, the
profile's own for blue — and open windows repaint at once ("Terminal follows
accent", on by default). bookokrat, the PDF and e-book reader, gets a matching
theme in its `config.yaml` (an entry named "Tuiple …", blue included); turning
the setting off brings back the theme you had. With the Cyrillic-layout setting
on, bookokrat's shortcuts also work on the Russian layout: tuiple writes the
Russian twin of every binding (Space+п for Space+g, д for l…) into a generated
block of its `keybindings.toml` and keeps it current.

Finder tags show as coloured dots after a name and in the preview; `#` sets
them on the marked files (a digit or a click toggles one), written straight
into the file so Finder and Spotlight see them. A disk plugged in appears in
the sidebar on its own, and the `⏏` beside it (or `e` on it) ejects it.

`M` opens the System window: CPU and memory charts over the last minutes above
the processes, sorted by CPU or memory (terminate or force-kill one); a
disk-usage view of the current folder that lists the biggest first, measures
subfolders in the background and remembers their sizes, so a second look is
instant (open, go up, send to the Trash, or jump to it in the list); and
Docker containers, Homebrew services and launchd agents, which start, stop,
restart and show logs from there — and `e` opens a shell inside a running
container (`docker exec -it`, bash where the image has it, sh otherwise);
exit it to come back.

With deletion set to use the Trash, the sidebar lists it with its item count.
Inside, `P` puts the marked items back where they were trashed from (read from
Finder's own record, so it works for anything Finder trashed) and `X` empties
it. The list shows the whole Trash as Finder does — iCloud Drive's included.
Without Full Disk Access for the terminal, macOS keeps the Trash closed to it;
Tuiple then lists it (and the folders in it) through Finder, and `P` selects
the item in Finder, where ⌘⌫ puts it back.

Shortcuts keep working on a Cyrillic keyboard layout — `ф` acts as `a`, `Ж` as
`:` — while typing (rename, search, commit messages) is never translated. Every
binding can be changed from the settings file, and the help screen always shows
what is actually in force.

## Keys

Press `?` in the app for the full list, `,` for settings.

The `Cmd` keys come through the iTerm2 profile of [nvim-ide](nvim-ide/README.md)
(`nvim-ide/install.sh --iterm`); in another terminal use the `Ctrl` ones.

Navigation

| Key | |
| --- | --- |
| `↑` `↓` / `k` `j` | Move the cursor |
| `Enter` `→` `l` | Enter directory, open file |
| `Backspace` `←` `h` | Up to the parent |
| `>` / `<` | Expand the folder in place / collapse it |
| `g` / `G` | Top / bottom |
| `Option+↑` / `Option+↓`, `Ctrl+U` / `Ctrl+D` | Half page up / down |
| `~` | Home directory |
| `:` | Go to path (Tab completes) |
| `[` / `]` | Back / forward |
| `Tab` / `Shift+Tab` | Switch panel |

Tabs

| Key | |
| --- | --- |
| `t` | New tab here |
| `T` | Open the folder under the cursor in a new tab |
| `w` | Close tab |
| `Cmd+Shift+T`, `Ctrl+T` | Reopen the tab just closed |
| `{` / `}` | Previous / next tab |
| `(` / `)` | Move the tab left / right (or drag it on the strip) |
| `1` … `9` | Jump to that tab |

Files

| Key | |
| --- | --- |
| `Space` | Mark / unmark |
| `Cmd+A`, `Ctrl+A` / `*` | Mark everything / invert the marks |
| `Esc` | Clear marks |
| `c` / `x` / `p` | Copy / cut / paste |
| `C` | Duplicate |
| `d` | Delete |
| `r` | Rename |
| `E` | Bulk rename marked (or all) in $EDITOR |
| `n` / `N` | New file / new directory |
| `z` / `Z` | Zip marked entries / extract the archive |
| `s` | Measure the size of marked directories |
| `I` | Get info |
| `y` | Copy the path to the clipboard |
| `O` / `Cmd+Shift+R`, `Ctrl+O` | Open with the default app / reveal in Finder |
| `u` / `U` | Undo / redo |
| `Y` | Action history |

Search, view, system

| Key | |
| --- | --- |
| `Cmd+Shift+A`, `Ctrl+P` | Command palette: find any action |
| `e` | Recent files and places |
| `f` / `F` | Search by name / in contents |
| `/` | Filter the current list |
| `'` | Bookmark this directory |
| `.` | Show hidden files (an eye in the status bar while they are shown) |
| `o n` `o s` `o d` | Sort by name / size / date; the same key again reverses it |
| `l` `-` `=` `_` `+` | Audio: play-pause, seek ±5s, seek ±30s |
| `B` / `V` | Show or hide the sidebar / the preview |
| `Cmd+R`, `Ctrl+R` | Run a project command |
| `Cmd+J`, `Option+F12` | Show / hide the terminal under the files |
| `Cmd+Shift+J`, `Ctrl+\` | Between the files and the terminal |
| `S` | Shell here, full screen |
| `,` | Settings |
| `&` | Background tasks (copies, archives, pushes…) |
| `M` | System: processes, disk usage, services |
| `#` | Finder tags of the marked files |
| `P` / `X` | In the Trash: put back / empty it |
| `Cmd+Shift+P`, `Ctrl+K` | Spotlight: apps, files anywhere, actions, sums |
| `?` | Every shortcut; `/` searches all its tabs at once, ↑ ↓ scroll |
| `q` | Quit |

Git

| Key | |
| --- | --- |
| `Cmd+9`, `Ctrl+G` | Git panel (commit, log with branch graph, stashes) |
| `b` | Branches, remotes and tags (`Tab` switches; `i` runs `git init` outside a repo) |
| `a` / `R` | Stage / unstage the file under the cursor |
| `D` | Discard its changes |
| `i` | Add it to .gitignore |
| `H` / `L` | Its history / blame |

## Cmd shortcuts

A terminal does not normally see the Command key. The iTerm2 profile that
[nvim-ide](nvim-ide/README.md) installs sends the Cmd combinations through as
escape sequences, which is how they reach Neovim — and Tuiple reads the same
sequences, so in that profile the keys mean here what they mean in the editor:

| Key | |
| --- | --- |
| `Cmd+Shift+A` | Find action (the palette) |
| `Cmd+Shift+P`, double `Shift` | Spotlight ([double Shift](nvim-ide/README.md#search-everywhere) needs a script) |
| `Cmd+E` | Recent files and places |
| `Cmd+Shift+O` / `Cmd+Shift+F` | Go to file / find in files |
| `Cmd+[` / `Cmd+]` | Back / forward |
| `Cmd+F` | Filter the current list |
| `Cmd+A` / `Cmd+D` / `Cmd+Backspace` | Select all / duplicate / delete |
| `Cmd+Z` / `Cmd+Shift+Z` | Undo / redo |

Anywhere else the plain keys above do the same job. Both spellings are ordinary
bindings (`"cmd+e"`, `"cmd+shift+a"`), so they can be rebound like any other.

## Following you back to the shell

A program cannot change its parent shell's directory, so exiting Tuiple normally
leaves you where you started. The wrapper fixes that:

```bash
eval "$(tuiple --shell-init zsh)"     # or bash; fish uses: tuiple --shell-init fish | source
```

That defines `tp`, which runs Tuiple and cds to wherever you exited. Rename the
function to taste — it is four lines of shell. Under the hood it is
`tuiple --cwd-file PATH`, which writes the final directory to a file on exit.

If you want Tuiple to open in the shell's directory rather than your home, set
`files.start_dir` to `cwd` in the settings — or to `last`, to come back to the
tabs of the previous session. A path on the command line always wins, and a run
started that way leaves the saved session alone.

## Optional tools

Everything below is optional — Tuiple degrades to a simpler view without them.

| Tool | For |
| --- | --- |
| `chafa` | Full-quality image and video viewing |
| `ffmpeg` | Video thumbnails, audio seeking |
| `pdftotext` | Text extraction from PDFs |
| `bookokrat` | Reading PDF, EPUB and DJVU |

```bash
brew install chafa ffmpeg poppler
```

`afplay`, `afinfo` and `qlmanage` ship with macOS.

## Settings

Press `,` to open the settings screen — six sections, arrow keys change values,
`e` edits the text ones, `r` resets the highlighted one. Changes are written
immediately to `~/.config/tuiple/config.json`; delete that file and the defaults
come back. Bookmarks live next to it in `bookmarks.json`, the action log in
`audit.jsonl`, the recent list in `recent.json` and the open tabs in
`session.json`. Set `TUIPLE_CONFIG` to run against a different settings file;
the log, the recent list and the session follow it.

When the editor is `nvim` with the [nvim-ide](nvim-ide/README.md) config from
this repository, a seventh section, **Neovim**, sets up the editor itself —
Vim or JetBrains keys (no modes: type, Shift+arrows select, Cmd+C / X / V), colour
scheme, line numbers, tabs, completion, which languages get a server —
in `~/.config/nvim-ide/settings.json`, read by Neovim on its next start.
Inside a git repository an eighth one, **Project**, overrides format on save
and style checks (off / project config / always) for that repository alone —
full reformatting in one project, none in another. Those two apply in a running
Neovim without a restart.

Deleting

| | Values | |
| --- | --- | --- |
| `delete.mode` | `timer` `trash` `permanent` | `timer` hides the file beside itself and purges it after the countdown; `trash` hands it to the macOS Trash, where Put Back keeps working; `permanent` removes it at once |
| `delete.timer_seconds` | 3–600 | How long `u` can still bring a timer-deleted file back |
| `delete.confirm` | `true` `false` | Whether `d` asks first |

One caveat about `trash`: macOS reserves taking things *out* of the Trash for
Finder. Undo works if your terminal has Full Disk Access (System Settings →
Privacy & Security); without it Tuiple says so, opens Finder on the item, and
leaves the action on the undo stack so `u` works once you have sorted it out.
The `timer` mode has no such problem — the file never leaves the directory.
If tuiple is killed before the countdown ends (the terminal window closed, a
crash), the next start finishes the overdue deletes.

The file list

| | Values | |
| --- | --- | --- |
| `files.icon_style` | `nerd` `simple` | Nerd Font glyphs, or plain symbols for a font without them |
| `files.start_dir` | `home` `cwd` `last` | Where `tuiple` opens when you give it no path; `last` restores the tabs you had open, each on the file, sort and open folders you left it with |
| `files.show_hidden` | `true` `false` | Dotfiles visible on start (`.` still toggles per session) |
| `files.sort` | `name` `size` `date` `type` | Starting sort order |
| `files.reverse_sort` | `true` `false` | Flip it — Z to A, smallest first, oldest first |
| `files.dirs_first` | `true` `false` | Group folders above files whatever the sort |
| `files.time_format` | `short` `iso` `relative` | `Jan 02 15:04`, `2026-01-02 15:04`, or `5m ago` |
| `files.binary_units` | `true` `false` | KiB of 1024 bytes, or kB of 1000 |
| `files.paste_conflict` | `rename` `skip` `overwrite` | What `p` does when the name is taken; an overwritten file goes to the Trash, and `u` puts it back |
| `files.icons` | `true` `false` | The per-type symbol in front of each row |

The preview panel

| | Values | |
| --- | --- | --- |
| `preview.media` | `true` `false` | Image, video and PDF rendering |
| `preview.line_numbers` | `true` `false` | The gutter in front of text |
| `preview.hex_dump` | `true` `false` | Binary files as hex, or just a note |
| `preview.dir_sizes` | `true` `false` | Walk a previewed directory to total it up |
| `preview.max_text_kb` | 4–65536 | Text files above this are not previewed |
| `preview.max_media_mb` | 1–4096 | Media files above this are skipped |

Layout and git

| | Values | |
| --- | --- | --- |
| `ui.sidebar` | `true` `false` | The favourites column on the left |
| `ui.preview` | `true` `false` | The preview panel on the right |
| `ui.sidebar_width_percent` | 10–40 | Share of the terminal it takes |
| `ui.preview_width_percent` | 15–60 | Same for the preview |
| `ui.terminal_height_percent` | 10–85 | How much of the window the built-in terminal takes |
| `ui.accent` | `blue` `purple` `pink` `red` `orange` `yellow` `green` `graphite` `terracotta` | Interface accent colour; Neovim's `accent` scheme follows it |
| `ui.appearance` | `auto` `light` `dark` | Light or dark colours; `auto` follows the terminal's background. Neovim, iTerm2 and bookokrat follow it with the accent |
| `ui.terminal_colors` | `true` `false` | The iTerm2 "nvim IDE" profile and bookokrat follow the accent too: terracotta's whole palette, the other accents' cursor and selection (bookokrat: a light theme in the accent); off puts back what was there |
| `git.enabled` | `true` `false` | Status markers, branch, `Ctrl+G`, `b`. Off means no background git calls at all |
| `git.poll_seconds` | 1–60 | How often `git status` is re-checked — raise it in huge repositories |
| `git.auto_fetch_minutes` | 0–120 | Fetch the open repository's remotes in the background this often (`0` = off); skipped while you are away, while a push or pull runs, or when anything fetched it recently |
| `keys.cyrillic_layout` | `true` `false` | Cyrillic keystrokes act as the QWERTY key in the same position — in tuiple, and in bookokrat through generated bindings |

Rebinding

Every shortcut has an action name — the ones `?` lists, lower case with dashes:
`delete`, `bulk-rename`, `search-name`, `git-panel`, and so on. Name one in
`keys.bindings` and it takes those keys instead; give it an empty list and it is
unbound. Anything you leave out keeps its default, and the help screen follows
whatever is in force.

```json
{
  "keys": {
    "bindings": {
      "delete": ["d", "x"],
      "bulk-rename": ["ctrl+r"],
      "quit": []
    }
  }
}
```

Opening files

`open.editor` and `open.shell` override `$EDITOR` and `$SHELL`. Beyond that,
opening is decided in three layers — a rule for the exact extension, then the
handler for that kind of file, then Tuiple's own behaviour.

`open.handlers` is the coarse one, and it is what the Opening tab edits: point a
whole kind of file at a command and be done. The kinds are `image`, `video`,
`pdf`, `ebook`, `audio`, `archive` and `default`; leave one out and the built-in
stays (chafa for pictures, bookokrat for books, the internal player for audio,
your editor for the rest).

```json
{
  "open": {
    "editor": "nvim",
    "handlers": {
      "pdf": "open -a Preview {}",
      "image": "open -a Preview {}",
      "audio": "mpv --no-video {}"
    },
    "rules": [
      { "extensions": [".md"], "command": "glow -p {}", "terminal": true },
      { "extensions": [".psd"], "command": "open -a Photoshop {}", "terminal": false }
    ]
  }
}
```

`{}` becomes the file path (appended if you leave it out). A handler starting
with `open` is treated as a GUI app and launched in the background; anything
else gets the terminal, and Tuiple comes back when it exits. `rules` says it
explicitly with `terminal`, and is there for the cases a whole kind is too broad
— one extension routed somewhere of its own.

## License

MIT. Built on the Charm stack.
