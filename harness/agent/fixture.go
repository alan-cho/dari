package agent

import herrors "dari/harness/errors"

type resettable interface {
	Reset()
}

func ResetFixture(client Client) error {
	broker, ok := client.tools.Settings.Market.Broker.(resettable)
	if !ok {
		return herrors.New(herrors.NoFixture, nil)
	}
	broker.Reset()
	return nil
}
