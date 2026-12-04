package agent

import (
	"testing"

	herrors "dari/harness/errors"
	"dari/harness/tools"
)

func TestResetFixture(t *testing.T) {
	config := marketToolConfig(t)
	broker := config.Settings.Market.Broker
	if _, err := broker.PlaceOrder(t.Context(), orderRequest()); err != nil {
		t.Fatal(err)
	}
	if err := ResetFixture(Client{startup: tools.Startup{Broker: broker}}); err != nil {
		t.Fatal(err)
	}
	account, _ := broker.Account(t.Context())
	if len(account.Positions) != 0 {
		t.Fatalf("positions after reset = %+v", account.Positions)
	}
	if err := ResetFixture(Client{}); !herrors.HasCode(err, herrors.NoFixture) {
		t.Fatalf("err = %v", err)
	}
}
