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
		CreatedAt:     feedback.GetCreatedAt(),
	}

	if comment := feedback.GetComment(); comment != nil {
		feedbackTable.Comment = sql.NullString{
			String: string(*comment),
			Valid:  true,
		}
	}

	feedbackAnswersTable := make([]schema.GameFeedbackAnswerTable, 0, len(feedbackAnswers))
	for _, answer := range feedbackAnswers {
		feedbackAnswersTable = append(feedbackAnswersTable, schema.GameFeedbackAnswerTable{
			ID:         uuid.UUID(answer.GetID()),
			FeedbackID: uuid.UUID(feedback.GetID()),
			QuestionID: uuid.UUID(answer.GetQuestionID()),
			Answer:     answer.GetAnswer(),
		})
	}

	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&feedbackTable).Error; err != nil {
			return fmt.Errorf("failed to create game feedback: %w", err)
		}

		if len(feedbackAnswersTable) > 0 {
			if err := tx.Create(&feedbackAnswersTable).Error; err != nil {
				return fmt.Errorf("failed to create game feedback answers: %w", err)
			}
		}

		return nil
	})
}
