package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	herrors "dari/harness/errors"
)

const (
	MessagesPath     = "/messages"
	FixtureResetPath = "/fixture/reset"
	SettingsPath     = "/settings"
	MarketBarsPath   = "/market/bars"
	MarketAssetsPath = "/market/assets"
	AccountPath      = "/market/account"
	OrdersPath       = "/orders"
)

func Send(ctx context.Context, baseURL string, request SendRequest) (SendResponse, error) {
	body, err := json.Marshal(request)
	if err != nil {
		return SendResponse{}, herrors.New(herrors.ServerRequest, err)
	}
	endpoint, err := url.JoinPath(baseURL, MessagesPath)
	if err != nil {
		return SendResponse{}, herrors.New(herrors.ServerRequest, err)
	}
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return SendResponse{}, herrors.New(herrors.ServerRequest, err)
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	httpResponse, err := http.DefaultClient.Do(httpRequest)
	if err != nil {
		return SendResponse{}, herrors.New(herrors.ServerRequest, err)
	}
	defer httpResponse.Body.Close()
	if httpResponse.StatusCode != http.StatusOK {
		return SendResponse{}, responseError(httpResponse)
	}
	var response SendResponse
	if err := json.NewDecoder(httpResponse.Body).Decode(&response); err != nil {
		return SendResponse{}, herrors.New(herrors.ServerResponse, err)
	}
	return response, nil
}

func responseError(response *http.Response) error {
	var body ErrorResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil || body.Code == "" {
		return herrors.New(herrors.ServerResponse, fmt.Errorf("server responded %s", response.Status))
	}
	if body.Detail != "" {
		return herrors.New(body.Code, errors.New(body.Detail))
	}
	return herrors.New(body.Code, fmt.Errorf("server responded %s", response.Status))
}

func ResetFixture(ctx context.Context, baseURL string) error {
	endpoint, err := url.JoinPath(baseURL, FixtureResetPath)
	if err != nil {
		return herrors.New(herrors.ServerRequest, err)
	}
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, nil)
	if err != nil {
		return herrors.New(herrors.ServerRequest, err)
	}
	httpResponse, err := http.DefaultClient.Do(httpRequest)
	if err != nil {
		return herrors.New(herrors.ServerRequest, err)
	}
	defer httpResponse.Body.Close()
	if httpResponse.StatusCode != http.StatusNoContent {
		return responseError(httpResponse)
	}
	return nil
}

func GetSettings(ctx context.Context, baseURL string) (SettingsInfo, error) {
	endpoint, err := url.JoinPath(baseURL, SettingsPath)
	if err != nil {
		return SettingsInfo{}, herrors.New(herrors.ServerRequest, err)
	}
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return SettingsInfo{}, herrors.New(herrors.ServerRequest, err)
	}
	httpResponse, err := http.DefaultClient.Do(httpRequest)
	if err != nil {
		return SettingsInfo{}, herrors.New(herrors.ServerRequest, err)
	}
	defer httpResponse.Body.Close()
	if httpResponse.StatusCode != http.StatusOK {
		return SettingsInfo{}, responseError(httpResponse)
	}
	var info SettingsInfo
	if err := json.NewDecoder(httpResponse.Body).Decode(&info); err != nil {
		return SettingsInfo{}, herrors.New(herrors.ServerResponse, err)
	}
	return info, nil
}

func ValidateSettings(ctx context.Context, baseURL string, settings Settings) (Settings, error) {
	body, err := json.Marshal(settings)
	if err != nil {
		return Settings{}, herrors.New(herrors.ServerRequest, err)
	}
	endpoint, err := url.JoinPath(baseURL, SettingsPath)
	if err != nil {
		return Settings{}, herrors.New(herrors.ServerRequest, err)
	}
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return Settings{}, herrors.New(herrors.ServerRequest, err)
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	httpResponse, err := http.DefaultClient.Do(httpRequest)
	if err != nil {
		return Settings{}, herrors.New(herrors.ServerRequest, err)
	}
	defer httpResponse.Body.Close()
	if httpResponse.StatusCode != http.StatusOK {
		return Settings{}, responseError(httpResponse)
	}
	var merged Settings
	if err := json.NewDecoder(httpResponse.Body).Decode(&merged); err != nil {
		return Settings{}, herrors.New(herrors.ServerResponse, err)
	}
	return merged, nil
}
