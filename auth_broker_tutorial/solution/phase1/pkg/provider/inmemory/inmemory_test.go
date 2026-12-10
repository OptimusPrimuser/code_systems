package inmemory_test

import (
	"testing"

	"example.com/auth-broker/pkg/provider/inmemory"
	"example.com/auth-broker/pkg/providertest"
)

func TestInMemoryConformance(t *testing.T) {
	providertest.RunConformance(t, inmemory.New())
}
