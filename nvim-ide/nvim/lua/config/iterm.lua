-- Cmd+C, Cmd+W, Cmd+T and friends belong to iTerm2 in a shell and to the
-- editor in the editor. The installer therefore makes two profiles that look
-- the same: "nvim IDE", and "nvim IDE editor", which passes those keys on as
-- well. Neovim switches its session to the second while it runs and back
-- when it leaves (iTerm2's SetProfile escape sequence).

local M = {}

local HOME, EDITOR = "nvim IDE", "nvim IDE editor"

local function installed()
  local path = vim.env.TUIPLE_ITERM_PROFILE
    or vim.fn.expand("~/Library/Application Support/iTerm2/DynamicProfiles/nvim-ide.json")
  local f = io.open(path, "r")
  if not f then
    return false
  end
  local raw = f:read("*a")
  f:close()
  return raw:find('"' .. EDITOR .. '"', 1, true) ~= nil
end

local function switch(name)
  vim.api.nvim_ui_send("\27]1337;SetProfile=" .. name .. "\7")
end

function M.setup()
  -- Only in a session that was started with our profile: any other one is
  -- the user's own, and there is no telling what to switch back to.
  if vim.env.ITERM_PROFILE ~= HOME or vim.env.TMUX or not vim.api.nvim_ui_send or not installed() then
    return
  end
  switch(EDITOR)
  local group = vim.api.nvim_create_augroup("ide_iterm", { clear = true })
  vim.api.nvim_create_autocmd({ "VimLeavePre", "VimSuspend" }, {
    group = group,
    callback = function()
      switch(HOME)
    end,
  })
  vim.api.nvim_create_autocmd("VimResume", {
    group = group,
    callback = function()
      switch(EDITOR)
    end,
  })
end

return M
