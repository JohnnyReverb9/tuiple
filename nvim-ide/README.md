# nvim IDE

LazyVim with PhpStorm-style controls (macOS keymap) and Tab completion.
Vim motions, the `<leader>` menus and every LazyVim default stay as they are:
the IDE shortcuts live on Cmd, Option and the F-keys, which vim itself leaves alone.
Coming from PhpStorm and not after Vim at all? See [JetBrains keys](#jetbrains-keys).

## Install

```bash
./install.sh                  # copy the config to ~/.config/nvim
./install.sh --link           # or symlink it — edit here, it works everywhere
./install.sh --iterm-default  # also make the "nvim IDE" iTerm2 profile the default
./install.sh --no-brew        # skip Homebrew packages
./install.sh --iterm          # only renew the iTerm2 profile and its mouse keys
./install.sh --double-shift   # only add double Shift to iTerm2, see Search Everywhere
```

What the script does:

1. `brew install`s neovim, ripgrep, fd, fzf, lazygit, tree-sitter-cli, node, python
   and the JetBrainsMono Nerd Font.
2. Moves the old `~/.config/nvim` to `~/.config/nvim.bak.<timestamp>` and puts this one in place.
3. Syncs plugins, then installs through Mason every language server, formatter, linter
   and debugger (gopls, basedpyright + ruff, intelephense, vtsls, clangd, html/css/emmet,
   tailwind, eslint, prettier, delve, codelldb…) plus the treesitter parsers. It waits
   for all of them, so the first real start is ready to work.
4. Creates the iTerm2 dynamic profile **"nvim IDE"**, which inherits your default
   profile and passes Cmd shortcuts through to Neovim.
5. Adds a `# >>> nvim-ide >>>` block to `~/.zshrc`: `EDITOR=nvim` (tuiple picks it up)
   and key bindings so the same keys don't print garbage in the shell.

Go and PHP need `go` and `php` themselves (`brew install go php`), otherwise their
language servers won't install.

Code style follows the project, as in JetBrains IDEs. Two settings choose how
(tuiple's Neovim tab, or `format_on_save` / `format_always` / `style_linters`
in `settings.json`): **Format on save** and **Style checks**, each *off*,
*project config* (the default, described below) or *always*. Tuiple's
**Project** tab overrides them per repository, stored under `projects` keyed by
the repository's top directory; Neovim reads changes to these without a restart.
With *always*, PHP is formatted by php-cs-fixer with PSR-12 where the project
has no config of its own (run bare, php-cs-fixer would instead write a config
file into the project and edit its `.gitignore`).

- **Format on save** only where the project declares a formatter — a
  `.php-cs-fixer.php`, `.prettierrc` (or `"prettier"` in `package.json`), an
  ESLint config, `[tool.ruff]` / `[tool.black]`, `.clang-format`, `.sqlfluff`,
  `stylua.toml`, `.editorconfig` for shell. Go (and Rust, Zig, Terraform) are
  always formatted — their style is the language's; Go uses `goimports`, not the
  stricter gofumpt. Elsewhere saving (and autosave on switching buffers) leaves
  the file alone; `Cmd+Alt+L` still reformats on request. Before this, the PHP
  language server rewrote every file it saved.
- **Style linters** likewise: phpcs only with a `phpcs.xml`, sqlfluff only with a
  `.sqlfluff` — without them they judge code by PEAR and ANSI SQL and flag
  nearly every line.
- **Indentation** is read from the file (tabs, or 2 / 4 / 8 spaces), like the
  IDE's "detect existing indents"; an `.editorconfig` wins, and the
  `tab_width` / `expand_tab` settings apply to new files.
- **Python** type checking runs in basedpyright's `standard` mode (pyright's
  default) rather than its strictest one; a `pyrightconfig.json` overrides it.
- Inline messages are shown for warnings and errors; hints such as "no type
  information" keep their gutter sign and appear on hover or with `]d`.

The rules live in `nvim/lua/config/style.lua`.

> [tuiple](../README.md#cmd-shortcuts) reads the same Cmd keys in this profile:
> Cmd+Shift+A, Cmd+Shift+P, Cmd+E, Cmd+Shift+O, Cmd+Shift+F and Cmd+[ / Cmd+] do there what they do here.

> Cmd shortcuts only work in the "nvim IDE" profile. Turn it on in
> iTerm2 → Settings → Profiles → nvim IDE → Other Actions → Set as Default, then open a new window.
> In that profile Cmd+D / Cmd+F / Cmd+R / Cmd+O / Cmd+[ ] no longer do their iTerm thing
> (split, find and so on) — they go to Neovim. Cmd+C/V/T/W/N and Cmd+digits are untouched.

**Terracotta terminal.** tuiple does this by itself when its accent changes
("Terminal follows accent" on its Layout tab). Without tuiple, or with that
off, give the terminal the paper background of the terracotta scheme by hand:

```bash
python3 iterm/colors.py terracotta   # python3 iterm/colors.py off to undo
```

It writes the colours into the "nvim IDE" profile (iTerm2 forgets changes made
to a dynamic profile in its settings window) for light mode, and open windows
repaint at once; a reinstall keeps them. For another profile, import
`iterm/Terracotta.itermcolors` under Profiles → Colors → Color Presets.

## Settings

Look, editing, completion and languages are read from
`~/.config/nvim-ide/settings.json` when Neovim starts (restart it or run
`:restart` after a change). You rarely need to touch the file: in
[tuiple](../README.md), press `,` and open the **Neovim** tab, which appears
when tuiple's editor is `nvim` with this config. Every key is optional;
`nvim/lua/config/ide.lua` lists them with their defaults.

```json
{
  "colorscheme": "catppuccin-mocha",
  "line_numbers": "relative",
  "margin": 100,
  "enter_accepts": "always",
  "languages": { "php": false }
}
```

The default colour scheme, `accent`, follows tuiple's accent colour (its
`ui.accent`): **terracotta** is a scheme of its own (`nvim/colors/terracotta.lua`,
ported from the Sublime Text Terracotta scheme — clay keywords, ochre strings,
plum constants, slate functions, umber types on warm paper); every other accent
is tokyonight with the accent as its blue, selection and current line, and
blue is tokyonight-day unchanged. tuiple's Appearance setting (`ui.appearance`:
auto / light / dark) picks the variant — terracotta's dark twin, tokyonight's
moon style — and auto leaves it to the terminal's background. Changing the accent in tuiple repaints a
running Neovim when its window gets the focus back. `terracotta` can also be
picked directly as the scheme.

Switching a language off drops its LazyVim extra (server, formatter,
linter, debugger); switching it on installs them on the next start.

Beyond the ones on by default there are Rust, Java, Kotlin, C#/F#, Ruby, Dart,
Swift, Vue, Svelte, Twig, XML, GraphQL, Prisma, Zig, Terraform, Elixir, Scala,
Haskell and R. They are off, but opening such a file offers to switch its
language on from the next start — once: the answer is remembered. Some need their toolchain
installed (`rustup`, a JDK, `dotnet`…). Any other language gets highlighting as
soon as a file of it is opened.

Files are recognised by content as well as by name: `.inc`, `.module`, `.do` and
unknown extensions that start with `<?php` are PHP, `.tpl` is Smarty. Your own
go under `file_types`: `{ "file_types": { "tpl": "html" } }`.

## JetBrains keys

`"keys": "jetbrains"` — **Keys** on tuiple's Neovim tab — turns Vim's modes off. A
file is always ready for typing, a selection is replaced by what you type or
paste, and deleted text never ends up in the clipboard. All the shortcuts below
work, over a selection too, and these join them:

| Key | |
| --- | --- |
| `Shift`+arrows, mouse | select |
| `Option+←/→`, `Cmd+←/→` | by word / to the edge of the line; with `Shift` they select |
| `Option+Backspace` | delete word |
| `Cmd+C` / `Cmd+X` / `Cmd+V` | copy / cut / paste; without a selection, the whole line |
| `Tab` / `Shift+Tab` | indent / unindent the selection |
| `Enter` / `Shift+Enter` while `Cmd+F` is open | next / previous match; `Esc` closes the search and leaves the cursor there |
| `Cmd+G` / `Cmd+Shift+G` | next / previous occurrence |
| `Cmd+L` | go to line |
| `Cmd+Shift+P`, double `Shift` | [search everywhere](#search-everywhere) |
| `Cmd+W` | close the file; the last one closes Neovim |
| `Cmd+Shift+[` / `]` | previous / next editor tab |
| `Cmd+1` / `Cmd+9` | project tree / git |
| `Cmd+T` | update project (`git pull`) |
| `Cmd+K` / `Cmd+Shift+K` | commit (lazygit) / push, after showing the commits |
| `Cmd+N` | generate / intention actions |
| `Cmd+Shift+C` | copy the file's path |

Vim is one key away: `Ctrl+O` runs a single normal-mode command, and `:VimKeys`
(also in Find Action) brings the modes back until it is run again.

`Cmd+C`, `Cmd+W`, `Cmd+T` and the like belong to iTerm2 in a shell. The installer
makes a second profile, **"nvim IDE editor"**, that looks the same and passes them
on; Neovim switches the session to it while it runs and back when it leaves. After
updating from a version without it, write the profiles again:

```bash
python3 iterm/make_profile.py iterm/keys.tsv "$HOME/Library/Application Support/iTerm2/DynamicProfiles/nvim-ide.json" "$HOME/.config/nvim-ide/cmd-keys.zsh"
```

**`Cmd+1` and `Cmd+9` do nothing?** iTerm2 takes Cmd+digit for its own tabs before
any profile sees it. Set iTerm2 → Settings → Keys → Navigation Shortcuts → *To
switch tabs* to *No Shortcut* (`Cmd+Shift+[` / `]` still switch them outside the
editor). Without that, `Option+1` and `Option+9` do the same.

## Search Everywhere

`Cmd+Shift+P` looks through files, classes and symbols, and actions at once;
with nothing typed it lists recent files. `name:42` opens the file at that line.
`Cmd+Shift+A` is the same window with actions only.

**Double Shift.** A terminal never tells a program that Shift alone was pressed, but
iTerm2 tells its own scripts. `./install.sh --double-shift` adds one that turns a
double Shift into `Cmd+Shift+P` while Neovim or tuiple is running. It needs iTerm2 →
Settings → General → Magic → *Enable Python API*, and iTerm2 downloads its Python
runtime the first time. The script does see every keystroke in iTerm2, as any
such script would; it keeps none of them and is short enough to read:
`iterm/double_shift.py`.

## Completion

| Key | |
| --- | --- |
| appears on its own | the first item is selected and previewed in grey right in the text |
| `Tab` | accept; with no menu — next snippet field, otherwise a plain Tab |
| `Shift+Tab` | previous snippet field |
| `↑` `↓` / `Ctrl+N` `Ctrl+P` | pick an item |
| `Enter` | accept, **only after you picked an item with the arrows**; otherwise just a new line |
| `Esc` | close the menu and leave insert mode in one press |
| `Ctrl+Space` | open the menu / documentation |
| `Cmd+Option+J` | snippets (live templates) |
| `Cmd+P` / `Ctrl+K` | parameter info |
| `Ctrl+B` / `Ctrl+F` | scroll documentation |

**Whole-line suggestions** in grey, as in PhpStorm: `Tab` takes the line, `Option+→`
one word (with JetBrains keys). They come from a small model running on this Mac, so
no code leaves it. Off by default; to switch them on:

```bash
brew install llama.cpp
```

then set **Whole-line suggestions** to *local* on tuiple's Neovim tab (`"inline_ai":
"local"`). The first start downloads the model, about 1.6 GB; `inline_model` names
another one from Hugging Face. The server listens on port 8012 of this machine only
(`$NVIM_IDE_LLAMA_PORT`) and turns web pages away.

Neovim starts the server and ends it on exit; several Neovims share one. After five
minutes without a suggestion (`$NVIM_IDE_LLAMA_IDLE`, in seconds) it frees the model's
memory, and typing loads the model again.

## PhpStorm keys

| Key | Action |
| --- | --- |
| `Cmd+S` | save all (buffers also autosave when you switch away) |
| `Cmd+Z` / `Cmd+Shift+Z` | undo / redo |
| `Cmd+Shift+O` | go to file |
| `Cmd+O` / `Cmd+Option+O` | go to class / symbol |
| `Cmd+E` | recent files |
| `Cmd+Shift+A` | find action (all commands) |
| `Cmd+F12` / `Option+7` | file structure / Structure panel |
| `Option+1`, `Cmd+1` | project tree: open it, move to it, close it; its open folders are remembered for each project |
| `Cmd+J`, `Option+F12` | terminal: open it, move to it, hide it |
| `Option+9`, `Cmd+9` | git (lazygit) |
| `Shift+F1` | every shortcut, searchable; also on tuiple's `?` screen |
| `Cmd+[` `Cmd+]`, `Cmd+Option+←/→` | back / forward |
| `Cmd+F` / `Cmd+Shift+F` | find in file / in path |
| `Cmd+R` / `Cmd+Shift+R` | replace in file / in path |
| `Cmd+B`, `Cmd+click`, middle button, hard press on the trackpad | go to declaration; on the declaration itself, its usages; on the path of a file, that file |
| `Cmd+Option+B` | go to implementation |
| `Cmd+Shift+B` | go to type declaration |
| `Option+F7` | find usages |
| `Shift+F6` | rename (with live preview) |
| `Option+Enter` | intention actions / quick fix |
| `Cmd+Option+L` | reformat code |
| `Ctrl+Option+O` | optimize imports |
| `F1` | quick documentation |
| `F2` / `Shift+F2` | next / previous problem |
| `Cmd+/` | comment |
| `Cmd+D` | duplicate line / selection |
| `Cmd+Backspace` | delete line |
| `Option+Shift+↑/↓`, `Cmd+Shift+↑/↓` | move line |
| `Option+↑` / `Option+↓` | extend / shrink selection |
| `Cmd+A` | select all |
| `F5` / `F9` | debug: start / resume |
| `F8` / `F7` / `Shift+F8` | step over / into / out |
| `Cmd+F8` | toggle breakpoint |

**The project** is the repository of the file you open, wherever Neovim was started from:
the tree, git, the terminal and every search work in it, and opening a file of another
project moves them there. Without a repository it is the folder with `go.mod`,
`composer.json`, `package.json` and the like.

**In the tree**, with JetBrains keys: type to search, `Enter` or a double click opens,
`←` / `→` close and open a folder, `Esc` goes back to the text, `Cmd+N` new file (a name
ending in `/` makes a folder), `Shift+F6` rename, `F5` copy, `F6` move, `Delete` or
`Cmd+Backspace` to the Trash, `Cmd+C` copy the path.

On a Mac the F-keys need `Fn` unless "Use F1, F2, etc. keys as standard function keys" is on.

Everything else is stock LazyVim: `Space` opens the which-key menu
(`Space Space` files, `Space /` grep, `Space c` code, `Space g` git, `Space d` debug,
`Space t` tests), `gd`/`gr`/`K`, `s` for a flash jump, `U` for redo.

## Where things are

- `nvim/lua/config/keymaps.lua` — the PhpStorm key layer
- `nvim/lua/config/jetbrains.lua` — JetBrains keys: editing without modes
- `nvim/lua/config/search_everywhere.lua` — Search Everywhere and Find Action
- `nvim/lua/config/inline.lua` — whole-line suggestions
- `nvim/lua/config/filetypes.lua`, `more_languages.lua` — recognising files, offering languages
- `iterm/double_shift.py` — double Shift, run by iTerm2
- `nvim/lua/config/iterm.lua` — switching to the editor's iTerm2 profile and back
- `nvim/lua/config/style.lua` — code style and indentation per project
- `nvim/lua/plugins/completion.lua` — completion behaviour (blink.cmp)
- `nvim/lua/plugins/languages.lua` — HTML/CSS/Emmet/bash; other languages are LazyVim extras chosen in the settings
- `nvim/lua/config/ide.lua` — the settings file, its keys and defaults
- `nvim/lua/config/options.lua` — options, most of them from the settings
- `nvim/.markdownlint.yaml` — Markdown lint rules (line-length warnings off)
- `iterm/keys.tsv` — which keys iTerm2 sends to Neovim; run `install.sh --iterm` after editing it
- `iterm/force-click.sh` — the hard press, a setting of iTerm2 itself; `--off` takes it out
- `iterm/editor-keys.tsv` — the ones it sends only while Neovim runs with JetBrains keys
- `iterm/colors.py`, `iterm/Terracotta.itermcolors` — the Terracotta terminal colours
