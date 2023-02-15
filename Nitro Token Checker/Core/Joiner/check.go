package joiner

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"

	http "github.com/bogdanfinn/fhttp"
)

func (in *Instance) CheckToken() CheckResponse {
	var Response BoostsCheck
	var Boosts int

	in.BuildBase64()

	req, err := http.NewRequest("GET", "https://discord.com/api/v9/users/@me/guilds/premium/subscription-slots", nil)

	if err != nil {
		return CheckResponse{Error: err}
	}

	in.AddHeaders(false, map[string]string{
		`authority`:          `discord.com`,
		`accept`:             `*/*`,
		`accept-language`:    `en-US,en`,
		`authorization`:      in.Token,
		`content-type`:       `application/json`,
		`dnt`:                `1`,
		`referer`:            `https://discord.com/channels/@me`,
		`sec-ch-ua-mobile`:   `?0`,
		`sec-fetch-dest`:     `empty`,
		`sec-fetch-mode`:     `cors`,
		`sec-fetch-site`:     `same-origin`,
		`user-agent`:         in.UserAgent,
		`x-debug-options`:    `bugReporterEnabled`,
		`x-discord-locale`:   `en-US`,
		`x-super-properties`: in.SuperProperties,
	}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return CheckResponse{Error: err}
	}

	switch resp.StatusCode {
	case 200, 201, 204:
	case 401:
		return CheckResponse{Status: "INVALID"}
	case 403:
		return CheckResponse{Status: "LOCKED"}
	case 429:
		return CheckResponse{Status: "RATELIMITED"}
	default:
		return CheckResponse{Status: fmt.Sprintf("%d", resp.StatusCode)}
	}

	json.NewDecoder(resp.Body).Decode(&Response)

	if len(Response) <= 0 {
		return CheckResponse{Status: "NONITRO", Boosts: 0}
	}

	for _, k := range Response {
		if !k.Canceled && k.CooldownEndsAt == "null" {
			Boosts++
		}
	}

	return CheckResponse{Status: "NITRO", Boosts: Boosts}
}

func (in *Instance) GetSession() error {
	req, err := http.NewRequest("GET", "https://discord.com/login", nil)

	if err != nil {
		return err
	}

	in.AddHeaders(true, map[string]string{}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return err
	}

	if !Ok(resp.StatusCode) {
		return fmt.Errorf("could not get sesssion, status code: %v", resp.StatusCode)
	}

	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)

	if err != nil {
		return err
	}

	jsFile := regexp.MustCompile(`<script src="\/assets\/([a-zA-z0-9]+)\.js`).FindAll(bodyText, -1)
	jsFileParsed := strings.Split(string(jsFile[3]), "assets/")[1]
	in.BuildNumber, err = in.GetBuildNumber(jsFileParsed)
	in.BuildBase64()

	if err != nil {
		return err
	}

	return nil
}
