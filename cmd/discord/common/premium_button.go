package common

import (
	"encoding/json"

	"github.com/bwmarrin/discordgo"
)

// PremiumButton opens the purchase dialog for a SKU. Discord adds the name and price.
//   - discordgo.Button always includes a label, but Discord does not allow it on premium buttons
type PremiumButton struct {
	SKUID string
}

func (PremiumButton) Type() discordgo.ComponentType {
	return discordgo.ButtonComponent
}

func (b PremiumButton) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{"type": b.Type(), "style": discordgo.PremiumButton, "sku_id": b.SKUID})
}
