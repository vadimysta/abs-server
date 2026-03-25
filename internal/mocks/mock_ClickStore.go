package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"
)

// MockClickStore is a mock implementation of the ClickStore interface.
type MockClickStore struct {
	mock.Mock
}

func (m *MockClickStore) Increment(ctx context.Context, campaignID int) error {
	args := m.Called(ctx, campaignID)
	return args.Error(0)
}
