package application

import (
	"context"
	"sync"

	"github.com/carlos/fleet-monitoring/backend/internal/domain"
)

type AlertPolicyService struct {
	mutex  sync.RWMutex
	policy domain.AlertPolicy
}

func NewAlertPolicyService(initial domain.AlertPolicy) *AlertPolicyService {
	return &AlertPolicyService{policy: initial.Normalize()}
}

func (service *AlertPolicyService) AlertPolicy(context.Context) (domain.AlertPolicy, error) {
	service.mutex.RLock()
	defer service.mutex.RUnlock()
	return service.policy, nil
}

func (service *AlertPolicyService) UpdateAlertPolicy(_ context.Context, policy domain.AlertPolicy) (domain.AlertPolicy, error) {
	if err := policy.Validate(); err != nil {
		return domain.AlertPolicy{}, err
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.policy = policy
	return service.policy, nil
}
