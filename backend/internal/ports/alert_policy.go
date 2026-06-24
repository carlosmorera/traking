package ports

import (
	"context"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

type AlertPolicyReader interface {
	AlertPolicy(ctx context.Context) (domain.AlertPolicy, error)
}

type AlertPolicyUseCase interface {
	AlertPolicyReader
	UpdateAlertPolicy(ctx context.Context, policy domain.AlertPolicy) (domain.AlertPolicy, error)
}
