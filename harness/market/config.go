package market

import herrors "dari/harness/errors"

const (
	FixtureBroker = "fixture"
	AlpacaBroker  = "alpaca"
	NoBroker      = "none"
)

func Name(broker Broker) string {
	switch broker.(type) {
	case *Fixture:
		return FixtureBroker
	case *Alpaca:
		return AlpacaBroker
	default:
		return NoBroker
	}
}

func Open(fixtureDir string, keyID string, secret string) (Broker, error) {
	if fixtureDir != "" {
		data, err := ReadFixture(fixtureDir)
		if err != nil {
			return nil, herrors.New(herrors.BrokerSetup, err)
		}
		return NewFixture(data), nil
	}
	if keyID == "" && secret == "" {
		return nil, nil
	}
	if keyID == "" || secret == "" {
		return nil, herrors.New(herrors.BrokerSetup, errAlpacaKeys)
	}
	return NewAlpaca(keyID, secret), nil
}
