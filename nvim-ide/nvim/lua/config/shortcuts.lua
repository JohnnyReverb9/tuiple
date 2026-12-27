-- Shift+F1: every shortcut in one list; type to search, Enter runs the one
-- picked. tuiple's help screen (?) shows the same file.

local M = {}

function M.list()
  local file = vim.fn.stdpath("config") .. "/shortcuts.json"
  local groups = vim.json.decode(table.concat(vim.fn.readfile(file), "\n"))
  local mode = require("config.ide").settings.keys
  local out = {}
  for _, group in ipairs(groups) do
    for _, item in ipairs(group.items) do
      if (group.only or mode) == mode and (item.only or mode) == mode then
        item.group = group.title
        item.text = table.concat({ item.desc, item.group, item.keys }, " ")
        out[#out + 1] = item
      end
    end
  end
  return out
end

function M.open()
  Snacks.picker.pick({
    title = "Shortcuts",
    items = M.list(),
    layout = { preset = "select", layout = { width = 0.6, min_width = 90, height = 0.8 } },
    sort = { fields = { "score:desc", "idx" } },
    format = function(item)
      local gap = string.rep(" ", math.max(1, 24 - vim.fn.strdisplaywidth(item.keys)))
      return {
        { item.keys .. gap, "Special" },
        { item.desc },
        { "  " .. item.group, "SnacksPickerComment" },
      }
    end,
    confirm = function(picker, item)
      picker:close()
      if item and item.lhs then
        vim.schedule(function()
          require("config.search_everywhere").run(item)
        end)
      end
    end,
  })
end

return M
