package repository

//go:generate go tool mockgen -source=$GOFILE -destination=mock/${GOFILE} -package=mock

import (
	"context"

	"github.com/traPtitech/trap-collection-server/src/domain"
	"github.com/traPtitech/trap-collection-server/src/domain/values"
)

type GameFeedback interface {
	GetFeedbackConfig(ctx context.Context, gameID values.GameID, lockType LockType) (bool, error)
	CreateGameFeedback(ctx context.Context, feedback *domain.GameFeedback, feedbackAnswers []*domain.GameFeedbackAnswer) error
}
