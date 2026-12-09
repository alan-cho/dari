package market

import herrors "dari/harness/errors"

const (
	AlpacaBroker = "alpaca"
	NoBroker     = "none"
)

func Name(broker Broker) string {
	if broker == nil {
		return NoBroker
	}
	return broker.Name()
}

func Open(keyID string, secret string, feed Feed) (Broker, error) {
	if keyID == "" && secret == "" {
		return nil, nil
	}
	if keyID == "" || secret == "" {
		return nil, herrors.New(herrors.BrokerSetup, errAlpacaKeys)
	}
	return NewAlpaca(keyID, secret, feed), nil
}
