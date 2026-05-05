-- Общие константы игры Color Drop.
local M = {}

-- Геометрия корзин в мировых координатах.
M.BASKETS = {
    red = { x = 80, y = 120, w = 100, h = 100 },
    blue = { x = 190, y = 120, w = 100, h = 100 },
    yellow = { x = 300, y = 120, w = 100, h = 100 }
}

-- Список возможных цветов падающих фигур.
M.COLORS = { "red", "blue", "yellow" }

-- Фиксированная логическая ширина и высота.
M.LOGICAL_WIDTH = 480
M.LOGICAL_HEIGHT = 800

return M
