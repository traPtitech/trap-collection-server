package gorm2

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/trap-collection-server/src/domain"
	"github.com/traPtitech/trap-collection-server/src/domain/values"
	"github.com/traPtitech/trap-collection-server/src/repository"
	"github.com/traPtitech/trap-collection-server/src/repository/gorm2/schema"
)

func TestGameFeedbackGetFeedbackConfig(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db, err := testDB.getDB(ctx)
	require.NoError(t, err)

	gameFeedbackRepository := NewGameFeedback(testDB)

	var visibility schema.GameVisibilityTypeTable
	err = db.
		Where("name = ?", schema.GameVisibilityTypePublic).
		Take(&visibility).Error
	require.NoError(t, err)

	gameIDEnabledTrue := values.NewGameID()
	gameIDEnabledFalse := values.NewGameID()
	gameIDNoConfig := values.NewGameID()

	games := []schema.GameTable2{
		{
			ID:               uuid.UUID(gameIDEnabledTrue),
			Name:             "feedback config enabled true",
			Description:      "description",
			VisibilityTypeID: visibility.ID,
			CreatedAt:        time.Now(),
		},
		{
			ID:               uuid.UUID(gameIDEnabledFalse),
			Name:             "feedback config enabled false",
			Description:      "description",
			VisibilityTypeID: visibility.ID,
			CreatedAt:        time.Now(),
		},
		{
			ID:               uuid.UUID(gameIDNoConfig),
			Name:             "feedback config no config",
			Description:      "description",
			VisibilityTypeID: visibility.ID,
			CreatedAt:        time.Now(),
		},
	}
	require.NoError(t, db.Create(&games).Error)

	configs := []schema.GameFeedbackConfigTable{
		{
			GameID:  uuid.UUID(gameIDEnabledTrue),
			Enabled: true,
		},
		{
			GameID:  uuid.UUID(gameIDEnabledFalse),
			Enabled: false,
		},
	}
	require.NoError(t, db.Create(&configs).Error)

	t.Cleanup(func() {
		cleanupCtx := context.Background()
		cleanupDB, err := testDB.getDB(cleanupCtx)
		require.NoError(t, err)

		require.NoError(t, cleanupDB.Unscoped().Delete(&configs).Error)
		require.NoError(t, cleanupDB.Unscoped().Delete(&games).Error)
	})

	testCases := map[string]struct {
		gameID        values.GameID
		expectedValue bool
		expectedErr   error
	}{
		"enabledがtrueの設定を取得できる": {
			gameID:        gameIDEnabledTrue,
			expectedValue: true,
		},
		"enabledがfalseの設定を取得できる": {
			gameID:        gameIDEnabledFalse,
			expectedValue: false,
		},
		"設定レコードが存在しない場合ErrRecordNotFound": {
			gameID:      gameIDNoConfig,
			expectedErr: repository.ErrRecordNotFound,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			enabled, err := gameFeedbackRepository.GetFeedbackConfig(
				ctx,
				testCase.gameID,
				repository.LockTypeNone,
			)

			if testCase.expectedErr != nil {
				assert.ErrorIs(t, err, testCase.expectedErr)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, testCase.expectedValue, enabled)
		})
	}
}

func TestGameFeedbackCreateGameFeedback(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, err := testDB.getDB(ctx)
	require.NoError(t, err)

	game := schema.GameTable2{
		ID:               uuid.UUID(values.NewGameID()),
		Name:             "test game",
		Description:      "game for test",
		VisibilityTypeID: 1,
		CreatedAt:        time.Now(),
	}
	gameVideo := schema.GameVideoTable2{
		ID:          uuid.UUID(values.NewGameVideoID()),
		GameID:      game.ID,
		VideoTypeID: 1,
		CreatedAt:   time.Now(),
	}
	gameImage := schema.GameImageTable2{
		ID:          uuid.UUID(values.NewGameImageID()),
		GameID:      game.ID,
		ImageTypeID: 1,
		CreatedAt:   time.Now(),
	}
	gameVersion := schema.GameVersionTable2{
		ID:          uuid.UUID(values.NewGameVersionID()),
		GameID:      game.ID,
		GameImageID: gameImage.ID,
		GameVideoID: gameVideo.ID,
		Name:        "test game version",
		Description: "game version for test",
		CreatedAt:   time.Now(),
	}

	feedbackID1 := values.NewGameFeedbackID()
	feedbackID2 := values.NewGameFeedbackID()
	comment := values.NewFeedbackComment("test comment")

	feedback1 := domain.NewGameFeedback(
		feedbackID1,
		values.GameVersionID(gameVersion.ID),
		&comment,
		time.Now(),
	)

	feedback2 := domain.NewGameFeedback(
		feedbackID2,
		values.GameVersionID(gameVersion.ID),
		nil,
		time.Now(),
	)

	question1 := schema.GameFeedbackQuestionTable{
		ID:            values.NewFeedbackQuestionID().UUID(),
		GameID:        game.ID,
		QuestionText:  "test question",
		AnswerType:    1,
		QuestionOrder: 1,
		CreatedAt:     time.Now(),
	}

	question2 := schema.GameFeedbackQuestionTable{
		ID:            values.NewFeedbackQuestionID().UUID(),
		GameID:        game.ID,
		QuestionText:  "test question",
		AnswerType:    1,
		QuestionOrder: 2,
		CreatedAt:     time.Now(),
	}

	feedbackAnswer1 := domain.NewGameFeedbackAnswer(
		values.NewGameFeedbackAnswerID(),
		feedbackID1,
		values.FeedbackQuestionID(question1.ID),
		1,
	)

	feedbackAnswer2 := domain.NewGameFeedbackAnswer(
		values.NewGameFeedbackAnswerID(),
		feedbackID1,
		values.FeedbackQuestionID(question2.ID),
		2,
	)

	feedbackAnswer3 := domain.NewGameFeedbackAnswer(
		values.NewGameFeedbackAnswerID(),
		feedbackID1,
		values.FeedbackQuestionID(question1.ID), //error case
		3,
	)

	feedbackAnswer4 := domain.NewGameFeedbackAnswer(
		values.NewGameFeedbackAnswerID(),
		feedbackID2,
		values.FeedbackQuestionID(question1.ID),
		4,
	)

	require.NoError(t, db.Create(&game).Error)
	require.NoError(t, db.Create(&gameImage).Error)
	require.NoError(t, db.Create(&gameVideo).Error)
	require.NoError(t, db.Create(&gameVersion).Error)
	require.NoError(t, db.Create(&question1).Error)
	require.NoError(t, db.Create(&question2).Error)
	t.Cleanup(func() {
		db := db.WithContext(context.Background())
		require.NoError(t, db.Unscoped().Where("id = ?", question1.ID).Delete(&schema.GameFeedbackQuestionTable{}).Error)
		require.NoError(t, db.Unscoped().Where("id = ?", question2.ID).Delete(&schema.GameFeedbackQuestionTable{}).Error)
		require.NoError(t, db.Unscoped().Where("id = ?", gameVersion.ID).Delete(&schema.GameVersionTable2{}).Error)
		require.NoError(t, db.Unscoped().Where("id = ?", gameImage.ID).Delete(&schema.GameImageTable2{}).Error)
		require.NoError(t, db.Unscoped().Where("id = ?", gameVideo.ID).Delete(&schema.GameVideoTable2{}).Error)
		require.NoError(t, db.Unscoped().Where("id = ?", game.ID).Delete(&schema.GameTable2{}).Error)
	})

	testCases := map[string]struct {
		feedback                *domain.GameFeedback
		sameIDFeedback          *domain.GameFeedback
		feedbackAnswers         []*domain.GameFeedbackAnswer
		wantFeedbackCount       int
		wantFeedbackAnswerCount int
		wantErr                 bool
	}{
		"正しく作成できる": {
			feedback:                feedback1,
			feedbackAnswers:         []*domain.GameFeedbackAnswer{feedbackAnswer1, feedbackAnswer2},
			wantFeedbackCount:       1,
			wantFeedbackAnswerCount: 2,
			wantErr:                 false,
		},
		"feedbackAnswerがない": {
			feedback:                feedback1,
			feedbackAnswers:         []*domain.GameFeedbackAnswer{},
			wantFeedbackCount:       1,
			wantFeedbackAnswerCount: 0,
			wantErr:                 false,
		},
		"feedbackCommentがnil": {
			feedback:                feedback2,
			feedbackAnswers:         []*domain.GameFeedbackAnswer{feedbackAnswer4},
			wantFeedbackCount:       1,
			wantFeedbackAnswerCount: 1,
			wantErr:                 false,
		},
		"feedbackAnswerのquestionIDが重複している場合はエラー": {
			feedback:                feedback1,
			feedbackAnswers:         []*domain.GameFeedbackAnswer{feedbackAnswer1, feedbackAnswer3},
			wantFeedbackCount:       0,
			wantFeedbackAnswerCount: 0,
			wantErr:                 true,
		},
		"feedbackのIDが重複している場合はエラー": {
			feedback: feedback1,
			sameIDFeedback: domain.NewGameFeedback(
				feedbackID1,
				values.GameVersionID(gameVersion.ID),
				&comment,
				time.Now(),
			),
			feedbackAnswers:         []*domain.GameFeedbackAnswer{feedbackAnswer1, feedbackAnswer2},
			wantFeedbackCount:       1,
			wantFeedbackAnswerCount: 2,
			wantErr:                 true,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			db := db.WithContext(ctx)

			t.Cleanup(func() {
				db := db.WithContext(context.Background())

				if len(testCase.feedbackAnswers) > 0 {
					answerIDs := make([]uuid.UUID, 0, len(testCase.feedbackAnswers))
					for _, a := range testCase.feedbackAnswers {
						answerIDs = append(answerIDs, uuid.UUID(a.GetID()))
					}
					err = db.Unscoped().Where("id IN ?", answerIDs).
						Delete(&schema.GameFeedbackAnswerTable{}).Error
					require.NoError(t, err)
				}

				err = db.Unscoped().Where("id = ?", uuid.UUID(testCase.feedback.GetID())).
					Delete(&schema.GameFeedbackTable{}).Error
				require.NoError(t, err)
			})

			repo := NewGameFeedback(testDB)
			err = repo.CreateGameFeedback(ctx, testCase.feedback, testCase.feedbackAnswers)

			if testCase.sameIDFeedback != nil {
				require.NoError(t, err)
				err = repo.CreateGameFeedback(ctx, testCase.sameIDFeedback, testCase.feedbackAnswers)
			}

			if testCase.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			var actualFeedbacks []schema.GameFeedbackTable
			err = db.Where("id = ?", uuid.UUID(testCase.feedback.GetID())).Find(&actualFeedbacks).Error
			require.NoError(t, err)
			assert.Len(t, actualFeedbacks, testCase.wantFeedbackCount)

			var actualFeedbackAnswers []schema.GameFeedbackAnswerTable
			err = db.Where("feedback_id = ?", uuid.UUID(testCase.feedback.GetID())).Find(&actualFeedbackAnswers).Error
			require.NoError(t, err)
			assert.Len(t, actualFeedbackAnswers, testCase.wantFeedbackAnswerCount)
		})
	}
}
