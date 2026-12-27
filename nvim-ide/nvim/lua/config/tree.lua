-- The project tree with JetBrains keys: letters search, as in the IDE's
-- Project window, so none of them deletes or moves a file by accident.
-- Changing files takes the IDE's own keys.

local M = {}

M.actions = {
  -- Enter and a double click open the file, found by typing or not.
  ide_open = function(picker, item)
    local actions = require("snacks.explorer.actions")
    if not item or item.dir or not picker.input.filter.meta.searching then
      return actions.actions.confirm(picker, item, { action = "confirm" })
    end
    local file = item.file
    actions.update(picker, { target = file })
    vim.schedule(function()
      vim.api.nvim_set_current_win(picker.main)
      vim.cmd.edit(vim.fn.fnameescape(file))
    end)
  end,
  -- Right opens a folder, Left closes it (or the one around).
  ide_expand = function(picker, item)
    if item and item.dir and not item.open then
      require("snacks.explorer.actions").actions.confirm(picker, item, { action = "confirm" })
    end
  end,
  -- Esc drops the search first, then goes back to the text.
  ide_leave = function(picker)
    if picker.input.filter.meta.searching or picker.input:get() ~= "" then
      picker.input:stopinsert()
      return require("snacks.explorer.actions").update(picker, { refresh = true })
    end
    if vim.api.nvim_win_is_valid(picker.main) then
      vim.api.nvim_set_current_win(picker.main)
    end
  end,
}

local list = {
  ["<CR>"] = "ide_open",
  ["<2-LeftMouse>"] = "ide_open",
  ["<Right>"] = "ide_expand",
  ["<Left>"] = "explorer_close",
  ["<Esc>"] = "ide_leave",
  ["<D-n>"] = "explorer_add",
  ["<F5>"] = "explorer_copy",
  ["<F6>"] = "explorer_move",
  ["<S-F6>"] = "explorer_rename",
  ["<Del>"] = "explorer_del",
  ["<D-BS>"] = "explorer_del",
  ["<D-c>"] = "explorer_yank",
  ["<BS>"] = false, -- goes above the project
  ["gg"] = false,
  ["zb"] = false,
  ["zt"] = false,
  ["zz"] = false,
}
for c in ("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._-"):gmatch(".") do
  list[c] = "ide_type_" .. c
  M.actions[list[c]] = {
    desc = "Search",
    action = function(picker)
      picker:focus("input", { show = true })
      vim.api.nvim_feedkeys(c, "n", false)
    end,
  }
end

M.win = {
  list = { keys = list },
  input = {
    keys = {
      ["<CR>"] = { "ide_open", mode = { "n", "i" } },
      ["<Esc>"] = { "ide_leave", mode = { "n", "i" } },
    },
  },
}

return M
