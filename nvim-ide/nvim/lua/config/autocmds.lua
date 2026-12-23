-- Autocmds are automatically loaded on the VeryLazy event
-- Default autocmds that are always set: https://github.com/LazyVim/LazyVim/blob/main/lua/lazyvim/config/autocmds.lua
--
-- Add any additional autocmds here
-- with `vim.api.nvim_create_autocmd`
--
-- Or remove existing autocmds by their group name (which is prefixed with `lazyvim_` for the defaults)
-- e.g. vim.api.nvim_del_augroup_by_name("lazyvim_wrap_spell")

-- Code style and indentation follow the project (see config/style.lua).
require("config.style").setup()

-- Languages that are switched off are offered when a file needs them.
require("config.more_languages").setup()

-- Grey whole-line suggestions (settings).
require("config.inline").setup()

-- The "accent" colour scheme follows tuiple's accent (see config/accent.lua).
require("config.accent").setup()

-- :restart asks for Enter on the way out when any plugin had an error to
-- report, but the screen is already gone by then, so it looks frozen: about
-- every second restart, because noice does not know the event Neovim 0.12
-- sends for it. So Enter is pressed until Neovim is gone; one press can be
-- lost while the language servers are being stopped.
vim.api.nvim_create_autocmd("VimLeave", {
  group = vim.api.nvim_create_augroup("nvim_ide_restart", {}),
  callback = function()
    if vim.v.exitreason == "restart" then
      assert(vim.uv.new_timer()):start(0, 50, function()
        vim.api.nvim_input("<CR>")
      end)
    end
  end,
})
