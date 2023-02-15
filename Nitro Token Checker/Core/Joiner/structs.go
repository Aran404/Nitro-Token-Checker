package joiner

import (
	tls_client "github.com/bogdanfinn/tls-client"
)

type Config struct {
	License        string `json:"license"`
	Threads        int    `json:"threads"`
	Proxyless      bool   `json:"proxyless"`
	APIKey         string `json:"apiKey"`
	Fingerprinting struct {
		UserAgent     string `json:"userAgent"`
		ChromeVersion string `json:"chromeVersion"`
		ClientTimeout int    `json:"clientTimeout"`
	} `json:"fingerprinting"`
}

type Instance struct {
	Client            tls_client.HttpClient
	OS                string
	Token             string
	SechChUa          string
	UserAgent         string
	Invite            string
	BuildNumber       string
	SuperProperties   string
	ContextProperties string
}

type BoostsCheck []struct {
	ID                       string      `json:"id"`
	SubscriptionID           string      `json:"subscription_id"`
	PremiumGuildSubscription interface{} `json:"premium_guild_subscription"`
	Canceled                 bool        `json:"canceled"`
	CooldownEndsAt           string      `json:"cooldown_ends_at"`
}

type CheckResponse struct {
	Boosts int
	Error  error
	Status string
}
