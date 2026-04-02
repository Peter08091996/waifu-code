package tui

import (
	"github.com/Peter08091996/waifu-code/internal/config"
)

// SelectSprite is kept for compatibility but returns empty — sprites removed.
func SelectSprite(_ config.WaifuMode) string {
	return ""
}
