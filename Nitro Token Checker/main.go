package main

import (
	auth "DiscordJoiner/Core/Auth"
	client "DiscordJoiner/Core/Client"
	joiner "DiscordJoiner/Core/Joiner"
	utils "DiscordJoiner/Core/Utils"
	"strings"
	"sync"
	"time"
)

var (
	OneBoosts, TwoBoosts, NoBoosts, NoNitro, Locked, Invalid, Ratelimited int
	Config                                                                joiner.Config
	name                                                                  = "Nitro Token Checker"
	ownerid                                                               = "LCDmGSlZxE"
	version                                                               = "1.0"
	Tokens                                                                []string
	Proxies                                                               *utils.Iterator
	Wg                                                                    sync.WaitGroup
	Invite, Delay                                                         string
)

func init() {
	utils.Clear()

	Config = utils.LoadConfig("./config.json")

	auth.Api(name, ownerid, version)
	auth.Init()
	auth.License(Config.License)

	Tokens = utils.Readlines("Data/tokens.txt")

	if !Config.Proxyless {
		Proxies = utils.NewFromFile("Data/proxies.txt")
	}

	files := []string{"2_boosts.txt", "1_boost.txt", "no_boosts.txt", "no_nitro.txt"}

	for _, v := range files {
		utils.DestroyFile("Output/" + v)
	}

	Config.Fingerprinting.ChromeVersion = strings.Split(Config.Fingerprinting.ChromeVersion, ".")[0]
}

func createThread(proxy, token string) {
	var (
		OS       string
		SechChUa string
	)
	_, details, tlsClient, err := client.NewTlsClient("", true, 60)

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	userAgent := details["UserAgent"].(string)

	if strings.Contains(userAgent, "Chrome/") {
		SechChUa = strings.Split(strings.Split(userAgent, "Chrome/")[1], ".")[0]
	}

	if client.NotBlacklistedOS(userAgent) {
		if strings.Contains(userAgent, "Macintosh") {
			OS = "macOS"
		} else if strings.Contains(userAgent, "Windows") {
			OS = "Windows"
		}
	}

	if strings.Contains(token, ":") {
		token = strings.Split(token, ":")[2]
	}

	in := joiner.Instance{
		UserAgent: userAgent,
		SechChUa:  SechChUa,
		OS:        OS,
		Client:    tlsClient,
		Token:     token,
	}

	err = in.GetSession()

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	resp := in.CheckToken()

	if resp.Error != nil {
		utils.LogError("%v", resp.Error)
		return
	}

	switch resp.Status {
	case "INVALID":
		utils.LogError("Invalid >> %v", token)
		utils.DeleteLine("Data/tokens.txt", token)
		Invalid++
		return
	case "LOCKED":
		utils.LogError("Locked >> %v", token)
		utils.DeleteLine("Data/tokens.txt", token)
		Locked++
		return
	case "RATELIMITED":
		utils.LogError("Ratelimited >> %v", token)
		utils.DeleteLine("Data/tokens.txt", token)
		Ratelimited++
		return
	case "NONITRO":
		utils.LogError("No Nitro >> %v", token)
		utils.DeleteLine("Data/tokens.txt", token)
		utils.AppendLine("Output/no_nitro.txt", token)
		NoNitro++
		return
	}

	if resp.Boosts == 1 {
		utils.LogError("1 Boost >> %v", token)
		utils.DeleteLine("Data/tokens.txt", token)
		utils.AppendLine("Output/1_boost.txt", token)
		OneBoosts++
		return
	} else if resp.Boosts == 2 {
		utils.LogError("2 Boost >> %v", token)
		utils.DeleteLine("Data/tokens.txt", token)
		utils.AppendLine("Output/2_boosts.txt", token)
		TwoBoosts++
		return
	} else if resp.Boosts == 0 && resp.Status == "NITRO" {
		utils.LogError("No Boosts >> %v", token)
		utils.DeleteLine("Data/tokens.txt", token)
		utils.AppendLine("Output/no_boosts.txt", token)
		NoBoosts++
	}
}

func main() {
	utils.Clear()

	go func() {
		for {
			utils.Title("Opti Boosts ^| 1 Boost:  %d ^| 2 Boosts:  %d ^| No Boosts:  %d ^| No Nitro: %d ^| Locked: %d ^| Invalid: %d ^| Ratelimited: %d", OneBoosts, TwoBoosts, NoBoosts, NoNitro, Locked, Invalid, Ratelimited)
			time.Sleep(time.Millisecond * 20)
		}
	}()

	start := time.Now()

	guard := make(chan struct{}, Config.Threads)

	for _, v := range Tokens {
		Wg.Add(1)

		var Proxy string

		if !Config.Proxyless {
			Proxy = Proxies.Next()
		}

		guard <- struct{}{}
		go func(token string) {
			createThread(Proxy, token)
			Wg.Done()
			<-guard
		}(v)
	}

	Wg.Wait()

	end := time.Since(start).Seconds()

	utils.LogSuccess("Checked %d token(s) in %v seconds!", len(Tokens), end)
}
