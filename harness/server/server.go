package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"
	"strings"

	"dari/harness/agent"
	"dari/harness/api"
	herrors "dari/harness/errors"
)

func NewHandler(client agent.Client, reads Reads) http.Handler {
	mux := http.NewServeMux()
	assets := &assetCache{}
	mux.HandleFunc("GET "+api.MarketAssetsPath, readHandler(func(r *http.Request) (any, error) { return marketAssets(r.Context(), reads, assets) }))
	mux.HandleFunc("GET "+api.MarketBarsPath, readHandler(func(r *http.Request) (any, error) { return chartBars(r.Context(), reads, r.URL.Query()) }))
	mux.HandleFunc("GET "+api.AccountPath, readHandler(func(r *http.Request) (any, error) { return account(r.Context(), reads) }))
	mux.HandleFunc("GET "+api.OrdersPath, readHandler(func(r *http.Request) (any, error) { return orders(r.Context(), reads, r.URL.Query()) }))
	mux.HandleFunc("POST "+api.MessagesPath, sendHandler(client))
	mux.HandleFunc("POST "+api.FixtureResetPath, resetHandler(client))
	mux.HandleFunc("GET "+api.SettingsPath, func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, client.Info()) })
	mux.HandleFunc("POST "+api.SettingsPath, validateHandler(client))
	return mux
}

func sendHandler(client agent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response, err := send(r.Context(), client, r.Body)
		if err != nil {
			log.Println(err)
			status, body := errorResponse(err)
			writeJSON(w, status, body)
			return
		}
		writeJSON(w, http.StatusOK, response)
	}
}

func validateHandler(client agent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		merged, err := validateSettings(client, r.Body)
		if err != nil {
			status, body := errorResponse(err)
			writeJSON(w, status, body)
			return
		}
		writeJSON(w, http.StatusOK, merged.API())
	}
}

func validateSettings(client agent.Client, body io.Reader) (agent.Settings, error) {
	var settings api.Settings
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&settings); err != nil {
		return agent.Settings{}, herrors.New(herrors.BadRequest, err)
	}
	return client.Merge(settings)
}

func resetHandler(client agent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if err := agent.ResetFixture(client); err != nil {
			status, body := errorResponse(err)
			writeJSON(w, status, body)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func send(ctx context.Context, client agent.Client, body io.Reader) (api.SendResponse, error) {
	request, err := decode(body)
	if err != nil {
		return api.SendResponse{}, err
	}
	settings, err := client.Merge(request.Settings)
	if err != nil {
		return api.SendResponse{}, err
	}
	messages, reply, usage, err := agent.Send(ctx, client, settings, request.Messages, request.Input)
	if err != nil {
		return api.SendResponse{}, err
	}
	return api.SendResponse{Messages: messages, Reply: reply, Usage: usage, Settings: settings.API()}, nil
}

func decode(body io.Reader) (api.SendRequest, error) {
	var request api.SendRequest
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return api.SendRequest{}, herrors.New(herrors.BadRequest, err)
	}
	return request, validate(request)
}

func validate(request api.SendRequest) error {
	if strings.TrimSpace(request.Input) == "" {
		return herrors.New(herrors.BadRequest, errors.New("input is empty"))
	}
	for index, message := range request.Messages {
		if err := validateMessage(message); err != nil {
			return herrors.New(herrors.BadRequest, fmt.Errorf("message %d: %w", index, err))
		}
	}
	return nil
}

func validateMessage(message api.Message) error {
	if message.Role != api.User && message.Role != api.Assistant {
		return fmt.Errorf("unknown role %q", message.Role)
	}
	for index, block := range message.Blocks {
		if err := validateBlock(message.Role, block); err != nil {
			return fmt.Errorf("block %d: %w", index, err)
		}
	}
	return nil
}

func validateBlock(role api.Role, block api.Block) error {
	switch block.Type {
	case api.Text:
		return nil
	case api.ToolUse:
		if role != api.Assistant {
			return errors.New("tool_use is only allowed in assistant messages")
		}
		if block.ID == "" || block.Name == "" {
			return errors.New("tool_use needs an id and a name")
		}
		return nil
	case api.ToolResult:
		if role != api.User {
			return errors.New("tool_result is only allowed in user messages")
		}
		if block.ToolUseID == "" {
			return errors.New("tool_result needs a tool_use_id")
		}
		return nil
	default:
		return fmt.Errorf("unknown block type %q", block.Type)
	}
}

func errorResponse(err error) (int, api.ErrorResponse) {
	var harnessErr *herrors.Error
	if !errors.As(err, &harnessErr) {
		harnessErr = herrors.New(herrors.Internal, err).(*herrors.Error)
	}
	return statusFor(harnessErr.Code), api.ErrorResponse{Code: harnessErr.Code, Description: harnessErr.Description(), Detail: detailFor(harnessErr)}
}

func detailFor(harnessErr *herrors.Error) string {
	if harnessErr.Cause == nil || !slices.Contains(clientFixable, harnessErr.Code) {
		return ""
	}
	return harnessErr.Cause.Error()
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Println(err)
	}
}
