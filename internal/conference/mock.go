package conference

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

const (
	conferenceLinkPrefix = "https://meet.example.com/conf-"
)

type MockConferenceService struct {
	FailureRate float64
	Latency     time.Duration
}

func NewMockConferenceService(failureRate float64, latency time.Duration) *MockConferenceService {
	return &MockConferenceService{
		FailureRate: failureRate,
		Latency:     latency,
	}
}

func (m *MockConferenceService) CreateConference(ctx context.Context, bookingID string) (string, error) {
	select {
	case <-time.After(m.Latency):
	case <-ctx.Done():
		return "", fmt.Errorf("conference service: %w", ctx.Err())
	}

	if rand.Float64() < m.FailureRate {
		return "", domain.ErrConferenceServiceInvalid
	}

	return conferenceLinkPrefix + bookingID, nil
}
