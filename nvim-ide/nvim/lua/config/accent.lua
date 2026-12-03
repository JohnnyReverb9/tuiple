-- The "accent" colour scheme: Neovim in tuiple's accent colour.
--
-- tuiple keeps the accent in its config (ui.accent in
-- ~/.config/tuiple/config.json, or $TUIPLE_CONFIG). Terracotta is a scheme
-- of its own (colors/terracotta.lua, the Sublime Text palette); every
-- other accent is tokyonight recoloured — its blue, the selection and the
-- current line take the accent's colours. Blue leaves tokyonight as it is.
--
-- tuiple's Appearance (light / dark / auto) picks the variant: terracotta
-- has a dark twin, the others use tokyonight's moon style. Changing the
-- accent or the appearance in tuiple repaints a running Neovim the next
-- time its window gets the focus back.

local M = {}

-- Same colours as theme/accent.go in tuiple: main, selection, current line.
M.palette = {
  purple = { light = { "#7e22ce", "#f3e8ff", "#f7f2fb" }, dark = { "#c099ff", "#3f2d66", "#2e2a45" } },
  pink = { light = { "#be185d", "#fce7f3", "#fbf1f6" }, dark = { "#f9a8d4", "#5b2a45", "#3a2a35" } },
  red = { light = { "#b91c1c", "#fee2e2", "#fbf1f1" }, dark = { "#ff8a8a", "#5c2a2e", "#3a2a2c" } },
  orange = { light = { "#c2410c", "#ffedd5", "#fbf3ec" }, dark = { "#ffa66c", "#5a3520", "#3a2e26" } },
  yellow = { light = { "#a16207", "#fef3c7", "#fbf7ea" }, dark = { "#ffd27a", "#54451f", "#38331f" } },
  green = { light = { "#15803d", "#dcfce7", "#f1f8f3" }, dark = { "#86efac", "#24493a", "#26352d" } },
  graphite = { light = { "#4b5563", "#e5e7eb", "#f3f4f6" }, dark = { "#c0c4cc", "#3a3d48", "#2c2e36" } },
}

local function config_path()
  local p = vim.env.TUIPLE_CONFIG
  if p and p ~= "" then
    return p
  end
  local base = vim.env.XDG_CONFIG_HOME
  if not base or base == "" then
    base = vim.fn.expand("~/.config")
  end
  return base .. "/tuiple/config.json"
end

local function read_config()
  local f = io.open(config_path(), "r")
  if not f then
    return {}
  end
  local raw = f:read("*a")
  f:close()
  local ok, cfg = pcall(vim.json.decode, raw)
  return ok and type(cfg) == "table" and type(cfg.ui) == "table" and cfg.ui or {}
end

--- tuiple's Appearance: "light", "dark" or "auto" (the terminal decides).
function M.appearance()
  local a = read_config().appearance
  return (a == "light" or a == "dark") and a or "auto"
end

--- The accent tuiple is set to ("blue" when unknown).
function M.current()
  local f = io.open(config_path(), "r")
  if not f then
    return "blue"
  end
  local raw = f:read("*a")
  f:close()
  local ok, cfg = pcall(vim.json.decode, raw)
  local accent = ok and type(cfg) == "table" and type(cfg.ui) == "table" and cfg.ui.accent
  return type(accent) == "string" and accent:lower() or "blue"
end

local applied

--- Paints Neovim in the current accent. The schemes are loaded directly
--- rather than with :colorscheme, which Neovim ignores when nested — and
--- `:colorscheme accent` is itself one.
function M.apply()
  local accent = M.current()
  local appearance = M.appearance()
  applied = accent .. "/" .. appearance
  -- A forced appearance sets 'background' first. Changing it reloads the
  -- scheme named in g:colors_name, so that is cleared for the moment.
  if appearance ~= "auto" and vim.o.background ~= appearance then
    vim.g.colors_name = nil
    vim.o.background = appearance
  end
  if accent == "terracotta" then
    vim.cmd.runtime("colors/terracotta.lua")
  else
    local dark = vim.o.background == "dark"
    local p = M.palette[accent]
    local ok, tokyonight = pcall(require, "tokyonight")
    if not ok then
      vim.cmd.runtime("colors/habamax.vim")
    else
      tokyonight.load({
        style = dark and "moon" or "day",
        on_colors = function(c)
          if not p then
            return -- blue: tokyonight's own
          end
          local main, sel, line = unpack(dark and p.dark or p.light)
          c.blue, c.border_highlight = main, main
          c.bg_visual, c.bg_highlight = sel, line
        end,
      })
    end
  end
  vim.g.colors_name = "accent"
end

function M.setup()
  vim.api.nvim_create_autocmd("FocusGained", {
    group = vim.api.nvim_create_augroup("ide_accent", { clear = true }),
    callback = function()
      if vim.g.colors_name == "accent" and M.current() .. "/" .. M.appearance() ~= applied then
        vim.cmd.colorscheme("accent") -- so ColorScheme listeners repaint too
      end
    end,
  })
end

return M
