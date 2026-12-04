package market

import (
	"dari/harness/config"
	herrors "dari/harness/errors"
)

const (
	brokerEnv     = "BROKER"
	fixtureDirEnv = "FIXTURE_DIR"
	FixtureBroker = "fixture"
)

func BrokerNames() []string {
	return []string{FixtureBroker}
}

func Load() (Broker, error) {
	if _, err := config.RequireOneOf(brokerEnv, BrokerNames()); err != nil {
		return nil, err
	}
	return loadFixture()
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
