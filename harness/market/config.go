package market

import (
	"dari/harness/config"
	herrors "dari/harness/errors"
)

const (
	brokerEnv       = "BROKER"
	fixtureDirEnv   = "FIXTURE_DIR"
	alpacaKeyIDEnv  = "ALPACA_API_KEY_ID"
	alpacaSecretEnv = "ALPACA_API_SECRET_KEY"
	FixtureBroker   = "fixture"
	AlpacaBroker    = "alpaca"
)

func BrokerNames() []string {
	return []string{AlpacaBroker, FixtureBroker}
}

func Load() (Broker, error) {
	name, err := config.RequireOneOf(brokerEnv, BrokerNames())
	if err != nil {
		return nil, err
	}
	if name == AlpacaBroker {
		return loadAlpaca()
	}
	return loadFixture()
}

func loadAlpaca() (Broker, error) {
	keyID, err := config.Require(alpacaKeyIDEnv)
	if err != nil {
		return nil, err
	}
	secret, err := config.Require(alpacaSecretEnv)
	if err != nil {
		return nil, err
	}
	return NewAlpaca(keyID, secret), nil
}

func loadFixture() (Broker, error) {
	dir, err := config.Require(fixtureDirEnv)
	if err != nil {
		return nil, err
	}
	data, err := ReadFixture(dir)
	if err != nil {
		return nil, herrors.New(herrors.BrokerSetup, err)
	}
	return NewFixture(data), nil
}
