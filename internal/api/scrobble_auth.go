package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/pdfrg/rptui/internal/config"
)

// scrobbleAuthParams configures the browser-based authorization flow shared by
// Last.fm and Libre.fm.
type scrobbleAuthParams struct {
	label        string
	apiBase      string
	authBase     string
	apiKey       string
	sharedSecret string
}

// LastFMDoAuth runs the one-time Last.fm authorization flow.
// It opens the browser for the user to grant access, then fetches the session key.
// Returns the session key or an error.
func LastFMDoAuth() (string, error) {
	if LastFMAPIKey == "" || LastFMSharedSecret == "" {
		return "", fmt.Errorf("last.fm API key and secret not configured (build with -ldflags)")
	}
	return scrobbleDoAuth(scrobbleAuthParams{
		label:        "Last.fm",
		apiBase:      lastFMAPIBase,
		authBase:     lastFMAuthBase,
		apiKey:       LastFMAPIKey,
		sharedSecret: LastFMSharedSecret,
	})
}

// LibreFMDoAuth runs the one-time Libre.fm authorization flow.
// API key/secret are taken from the config file when set, falling back to the
// values compiled into the binary.
func LibreFMDoAuth(cfg *config.Config) (string, error) {
	apiKey := cfg.LibreFM.APIKey
	if apiKey == "" {
		apiKey = LibreFMAPIKey
	}
	sharedSecret := cfg.LibreFM.SharedSecret
	if sharedSecret == "" {
		sharedSecret = LibreFMSharedSecret
	}
	if apiKey == "" || sharedSecret == "" {
		return "", fmt.Errorf("libre.fm API key and secret not configured (set librefm.api_key and librefm.shared_secret in config, or build with -ldflags)")
	}
	return scrobbleDoAuth(scrobbleAuthParams{
		label:        "Libre.fm",
		apiBase:      libreFMAPIBase,
		authBase:     libreFMAuthBase,
		apiKey:       apiKey,
		sharedSecret: sharedSecret,
	})
}

// scrobbleDoAuth performs the token-based authorization flow:
// request a token, have the user approve it in the browser, then exchange it
// for a session key.
func scrobbleDoAuth(p scrobbleAuthParams) (string, error) {
	client := &http.Client{Timeout: 10 * time.Second}

	// Step 1: Get a request token
	token, err := scrobbleGetToken(client, p)
	if err != nil {
		return "", fmt.Errorf("failed to get request token: %w", err)
	}
	fmt.Printf("Request token obtained: %s\n", token)

	// Step 2: Open browser for user authorization
	authURL := fmt.Sprintf("%s?api_key=%s&token=%s", p.authBase, url.QueryEscape(p.apiKey), url.QueryEscape(token))
	fmt.Printf("Opening browser for %s authorization...\n", p.label)
	fmt.Printf("If the browser doesn't open, visit this URL:\n  %s\n\n", authURL)
	OpenBrowser(authURL)

	// Step 3: Poll for session key (user must authorize in browser first)
	fmt.Println("Waiting for authorization (press Ctrl+C to cancel)...")
	sessionKey, err := scrobblePollSession(client, p, token)
	if err != nil {
		return "", fmt.Errorf("failed to get session: %w", err)
	}

	fmt.Println("Authorization successful!")
	return sessionKey, nil
}

func scrobbleGetToken(client *http.Client, p scrobbleAuthParams) (string, error) {
	params := map[string]string{
		"method":  "auth.getToken",
		"api_key": p.apiKey,
	}
	body, err := scrobbleAuthGET(client, p, params)
	if err != nil {
		return "", err
	}

	var result struct {
		Token string `json:"token"`
		Error int    `json:"error"`
		Msg   string `json:"message"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse token response: %w", err)
	}
	if result.Error != 0 {
		return "", fmt.Errorf("%s error %d: %s", p.label, result.Error, result.Msg)
	}
	if result.Token == "" {
		return "", fmt.Errorf("empty token in response")
	}
	return result.Token, nil
}

func scrobblePollSession(client *http.Client, p scrobbleAuthParams, token string) (string, error) {
	deadline := time.Now().Add(5 * time.Minute)
	for time.Now().Before(deadline) {
		time.Sleep(3 * time.Second)

		params := map[string]string{
			"method":  "auth.getSession",
			"api_key": p.apiKey,
			"token":   token,
		}
		body, err := scrobbleAuthGET(client, p, params)
		if err != nil {
			fmt.Printf("  Retrying... (%v)\n", err)
			continue
		}

		var result struct {
			Session struct {
				Key  string `json:"key"`
				Name string `json:"name"`
			} `json:"session"`
			Error   int    `json:"error"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(body, &result); err != nil {
			continue
		}

		if result.Session.Key != "" {
			fmt.Printf("  Authorized as: %s\n", result.Session.Name)
			return result.Session.Key, nil
		}

		// Error 14 = token not authorized yet, keep polling
		if result.Error == 14 {
			fmt.Print(".")
			continue
		}

		// Other errors are fatal
		return "", fmt.Errorf("%s error %d: %s", p.label, result.Error, result.Message)
	}
	return "", fmt.Errorf("authorization timed out after 5 minutes")
}

// scrobbleAuthGET performs a signed GET request against the service API and
// returns the response body.
func scrobbleAuthGET(client *http.Client, p scrobbleAuthParams, params map[string]string) ([]byte, error) {
	params["api_sig"] = signScrobbleParams(params, p.sharedSecret)
	params["format"] = "json"

	u, err := url.Parse(p.apiBase)
	if err != nil {
		return nil, fmt.Errorf("invalid API URL: %w", err)
	}
	q := u.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", scrobbleUserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}
