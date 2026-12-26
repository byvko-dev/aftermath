package constants

import (
	"os"
	"strings"
)

// DiscordProductSKUs maps product ids to Discord SKU ids. The first SKU is for sale, the others are only recognized on past purchases.
var DiscordProductSKUs = parseProductSKUs(os.Getenv("DISCORD_PRODUCT_SKUS"))

// DiscordStoreURL returns a link to the store page of a product. The bot user and its application share the same id.
func DiscordStoreURL(sku string) string {
	return "https://discord.com/application-directory/" + DiscordBotUserID + "/store/" + sku
}

func parseProductSKUs(value string) map[string][]string {
	skus := make(map[string][]string)
	for pair := range strings.SplitSeq(value, ",") {
		product, sku, ok := strings.Cut(strings.TrimSpace(pair), "=")
		if ok && product != "" && sku != "" {
			skus[product] = append(skus[product], sku)
		}
	}
	return skus
}
