package gorm2

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/traPtitech/trap-collection-server/src/domain"
	"github.com/traPtitech/trap-collection-server/src/domain/values"
	"github.com/traPtitech/trap-collection-server/src/repository"
	"github.com/traPtitech/trap-collection-server/src/repository/gorm2/schema"
	"gorm.io/gorm"
)

type GameFeedback struct {
	db *DB
}

var _ repository.GameFeedback = (*GameFeedback)(nil)

func NewGameFeedback(db *DB) *GameFeedback {
	return &GameFeedback{
		db: db,
	}
}

func (g *GameFeedback) GetFeedbackConfig(ctx context.Context, gameID values.GameID, lockType repository.LockType) (bool, error) {
	db, err := g.db.getDB(ctx)
	if err != nil {
		return false, fmt.Errorf("failed to get db: %w", err)
	}

	db, err = g.db.setLock(db, lockType)
	if err != nil {
		return false, fmt.Errorf("failed to set lock: %w", err)
	}

	var config schema.GameFeedbackConfigTable
	err = db.Where("game_id = ?", uuid.UUID(gameID)).Take(&config).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, repository.ErrRecordNotFound
	}
	if err != nil {
		return false, fmt.Errorf("failed to get game feedback config: %w", err)
	}

	return config.Enabled, nil
}

func (g *GameFeedback) CreateGameFeedback(ctx context.Context, feedback *domain.GameFeedback, feedbackAnswers []*domain.GameFeedbackAnswer) error {
	db, err := g.db.getDB(ctx)
	if err != nil {
		return fmt.Errorf("failed to get db: %w", err)
	}

	feedbackTable := schema.GameFeedbackTable{
		ID:            uuid.UUID(feedback.GetID()),
		GameVersionID: uuid.UUID(feedback.GetGameVersionID()),
		Comment: sql.NullString{
			String: string(*feedback.GetComment()),
			Valid:  true,
		},
		CreatedAt: feedback.GetCreatedAt(),
		Answers:   make([]schema.GameFeedbackAnswerTable, 0, len(feedbackAnswers)),
	}

	for _, answer := range feedbackAnswers {
		feedbackTable.Answers = append(feedbackTable.Answers, schema.GameFeedbackAnswerTable{
			ID:         uuid.UUID(answer.GetID()),
			FeedbackID: uuid.UUID(answer.GetFeedbackID()),
			QuestionID: uuid.UUID(answer.GetQuestionID()),
			Answer:     answer.GetAnswer(),
		})
	}

	err = db.Create(&feedbackTable).Error
	if err != nil {
		return fmt.Errorf("failed to create game feedback: %w", err)
	}

	return nil
}
