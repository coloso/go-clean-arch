package audit

import (
	"context"

	"github.com/bxcodec/go-clean-arch/domain"
)

//go:generate mockery --name AuditRepository
type AudiRepository interface {
	Store(ctx context.Context, audit domain.Audit) error
}

type Service struct {
	auditRepository AudiRepository
}

func NewService(auditRepository AudiRepository) *Service {
	return &Service{auditRepository: auditRepository}
}

func (s *Service) Store(ctx context.Context, audit domain.Audit) error {
	err := s.auditRepository.Store(ctx, audit)
	return err
}
