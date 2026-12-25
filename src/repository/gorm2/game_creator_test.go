package gorm2

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/trap-collection-server/src/domain"
	"github.com/traPtitech/trap-collection-server/src/domain/values"
	"github.com/traPtitech/trap-collection-server/src/repository"
	"github.com/traPtitech/trap-collection-server/src/repository/gorm2/schema"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func TestGetGameCreatorsByGameID(t *testing.T) {
	db, err := testDB.getDB(t.Context())
	require.NoError(t, err)

	now := time.Now()

	gameID1 := values.NewGameID()
	game1 := &schema.GameTable2{
		ID:               uuid.UUID(gameID1),
		Name:             "Test Game 1",
		VisibilityTypeID: 1,
	}
	gameID2 := values.NewGameID()
	game2 := &schema.GameTable2{
		ID:               uuid.UUID(gameID2),
		Name:             "Test Game 2",
		VisibilityTypeID: 1,
	}
	err = db.Create([]*schema.GameTable2{game1, game2}).Error
	require.NoError(t, err)
	t.Cleanup(func() {
		db, err := testDB.getDB(context.Background())
		require.NoError(t, err)
		err = db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&schema.GameTable2{}).Error
		require.NoError(t, err)
	})

	job1 := &schema.GameCreatorJobTable{
		ID:          uuid.New(),
		DisplayName: "job1",
	}
	job2 := &schema.GameCreatorJobTable{
		ID:          uuid.New(),
		DisplayName: "job2",
	}
	err = db.Create([]*schema.GameCreatorJobTable{job1, job2}).Error
	require.NoError(t, err)
	t.Cleanup(func() {
		db, err := testDB.getDB(context.Background())
		require.NoError(t, err)
		err = db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&schema.GameCreatorJobTable{}).Error
		require.NoError(t, err)
	})

	customJob1 := &schema.GameCreatorCustomJobTable{
		ID:          uuid.New(),
		DisplayName: "customJob1",
		GameID:      uuid.UUID(gameID1),
	}
	customJob2 := &schema.GameCreatorCustomJobTable{
		ID:          uuid.New(),
		DisplayName: "customJob2",
		GameID:      uuid.UUID(gameID2),
	}
	customJob3 := &schema.GameCreatorCustomJobTable{
		ID:          uuid.New(),
		DisplayName: "customJob3",
		GameID:      uuid.UUID(gameID2),
	}
	err = db.Create([]*schema.GameCreatorCustomJobTable{customJob1, customJob2, customJob3}).Error
	require.NoError(t, err)
	t.Cleanup(func() {
		db, err := testDB.getDB(context.Background())
		require.NoError(t, err)
		err = db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&schema.GameCreatorCustomJobTable{}).Error
		require.NoError(t, err)
	})

	creator1 := &schema.GameCreatorTable{
		ID:       uuid.New(),
		UserID:   uuid.New(),
		UserName: "creator1",
		GameID:   uuid.UUID(gameID1),
		CreatorJobs: []schema.GameCreatorJobTable{
			*job1,
		},
		CustomCreatorJobs: []schema.GameCreatorCustomJobTable{
			*customJob1,
		},
		CreatedAt: now,
	}
	creator2 := &schema.GameCreatorTable{
		ID:       uuid.New(),
		UserID:   uuid.New(),
		UserName: "creator2",
		GameID:   uuid.UUID(gameID2),
		CreatorJobs: []schema.GameCreatorJobTable{
			*job2,
		},
		CustomCreatorJobs: []schema.GameCreatorCustomJobTable{
			*customJob2,
			*customJob3,
		},
		CreatedAt: now,
	}
	creator3 := &schema.GameCreatorTable{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		UserName:  "creator3",
		GameID:    uuid.UUID(gameID2),
		CreatedAt: now.Add(1 * time.Hour),
	}

	testCases := map[string]struct {
		gameID      values.GameID
		allCreators []*schema.GameCreatorTable
		expected    []*domain.GameCreatorWithJobs
		err         error
	}{
		"一人を正しく取得できる": {
			gameID:      gameID1,
			allCreators: []*schema.GameCreatorTable{creator1, creator2},
			expected: []*domain.GameCreatorWithJobs{
				domain.NewGameCreatorWithJobs(
					domain.NewGameCreator(
						values.GameCreatorID(creator1.ID),
						values.TraPMemberID(creator1.UserID),
						values.NewGameIDFromUUID(creator1.GameID),
						values.TraPMemberName(creator1.UserName),
						creator1.CreatedAt),
					[]*domain.GameCreatorJob{
						domain.NewGameCreatorJob(
							values.GameCreatorJobID(job1.ID),
							values.GameCreatorJobDisplayName(job1.DisplayName),
							job1.CreatedAt,
						),
					},
					[]*domain.GameCreatorCustomJob{
						domain.NewGameCreatorCustomJob(
							values.GameCreatorJobID(customJob1.ID),
							values.GameCreatorJobDisplayName(customJob1.DisplayName),
							values.GameID(customJob1.GameID),
							customJob1.CreatedAt,
						),
					},
				),
			},
		},
		"複数人を正しく取得できる": {
			gameID:      gameID2,
			allCreators: []*schema.GameCreatorTable{creator1, creator2, creator3},
			expected: []*domain.GameCreatorWithJobs{
				domain.NewGameCreatorWithJobs(
					domain.NewGameCreator(
						values.GameCreatorID(creator2.ID),
						values.TraPMemberID(creator2.UserID),
						values.NewGameIDFromUUID(creator2.GameID),
						values.TraPMemberName(creator2.UserName),
						creator2.CreatedAt),
					[]*domain.GameCreatorJob{
						domain.NewGameCreatorJob(
							values.GameCreatorJobID(job2.ID),
							values.GameCreatorJobDisplayName(job2.DisplayName),
							job2.CreatedAt,
						),
					},
					[]*domain.GameCreatorCustomJob{
						domain.NewGameCreatorCustomJob(
							values.GameCreatorJobID(customJob2.ID),
							values.GameCreatorJobDisplayName(customJob2.DisplayName),
							values.GameID(customJob2.GameID),
							customJob2.CreatedAt,
						),
						domain.NewGameCreatorCustomJob(
							values.GameCreatorJobID(customJob3.ID),
							values.GameCreatorJobDisplayName(customJob3.DisplayName),
							values.GameID(customJob3.GameID),
							customJob3.CreatedAt,
						),
					},
				),
				domain.NewGameCreatorWithJobs(
					domain.NewGameCreator(
						values.GameCreatorID(creator3.ID),
						values.TraPMemberID(creator3.UserID),
						values.NewGameIDFromUUID(creator3.GameID),
						values.TraPMemberName(creator3.UserName),
						creator3.CreatedAt),
					[]*domain.GameCreatorJob{},
					[]*domain.GameCreatorCustomJob{},
				),
			},
		},
		"該当するゲームクリエイターがいない場合は空配列を返す": {
			gameID:      values.NewGameID(),
			allCreators: []*schema.GameCreatorTable{creator1, creator2},
			expected:    []*domain.GameCreatorWithJobs{},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			db, err := testDB.getDB(t.Context())
			require.NoError(t, err)

			err = db.Create(testCase.allCreators).Error
			require.NoError(t, err)
			t.Cleanup(func() {
				db, err := testDB.getDB(context.Background())
				require.NoError(t, err)
				err = db.Select(clause.Associations).Delete(testCase.allCreators).Error
				require.NoError(t, err)
			})

			repo := NewGameCreator(testDB)

			creatorsWithJobs, err := repo.GetGameCreatorsByGameID(t.Context(), testCase.gameID)

			if testCase.err != nil {
				assert.ErrorIs(t, err, testCase.err)
				return
			}

			assert.NoError(t, err)

			assert.Len(t, creatorsWithJobs, len(testCase.expected))

			for i, creatorWithJobs := range creatorsWithJobs {
				creator := creatorWithJobs.GetGameCreator()
				expectedCreator := testCase.expected[i].GetGameCreator()
				assert.Equal(t, expectedCreator.GetID(), creator.GetID())
				assert.Equal(t, expectedCreator.GetUserID(), creator.GetUserID())
				assert.Equal(t, expectedCreator.GetGameID(), creator.GetGameID())
				assert.Equal(t, expectedCreator.GetUserName(), creator.GetUserName())
				assert.WithinDuration(t, expectedCreator.GetCreatedAt(), creator.GetCreatedAt(), time.Second)

				actualJobsMap := make(map[values.GameCreatorJobID]*domain.GameCreatorJob, len(creatorWithJobs.GetJobs()))
				for _, job := range creatorWithJobs.GetJobs() {
					actualJobsMap[job.GetID()] = job
				}
				assert.Len(t, actualJobsMap, len(testCase.expected[i].GetJobs()))
				for _, expectedJob := range testCase.expected[i].GetJobs() {
					actualJob, ok := actualJobsMap[expectedJob.GetID()]
					assert.Truef(t, ok, "expected job ID %v not found in actual jobs", expectedJob.GetID())
					assert.Equal(t, expectedJob.GetID(), actualJob.GetID())
					assert.Equal(t, expectedJob.GetDisplayName(), actualJob.GetDisplayName())
					assert.WithinDuration(t, expectedJob.GetCreatedAt(), actualJob.GetCreatedAt(), time.Second)
				}

				actualCustomJobsMap := make(map[values.GameCreatorJobID]*domain.GameCreatorCustomJob, len(creatorWithJobs.GetCustomJobs()))
				for _, job := range creatorWithJobs.GetCustomJobs() {
					actualCustomJobsMap[job.GetID()] = job
				}
				assert.Len(t, actualCustomJobsMap, len(testCase.expected[i].GetCustomJobs()))
				for _, expectedJob := range testCase.expected[i].GetCustomJobs() {
					actualJob, ok := actualCustomJobsMap[expectedJob.GetID()]
					assert.Truef(t, ok, "expected custom job ID %v not found in actual custom jobs", expectedJob.GetID())
					assert.Equal(t, expectedJob.GetID(), actualJob.GetID())
					assert.Equal(t, expectedJob.GetDisplayName(), actualJob.GetDisplayName())
					assert.Equal(t, expectedJob.GetGameID(), actualJob.GetGameID())
					assert.WithinDuration(t, expectedJob.GetCreatedAt(), actualJob.GetCreatedAt(), time.Second)
				}
			}
		})
	}
}

func TestGetGameCreatorPresetJobsByCreatorID(t *testing.T) {
	db, err := testDB.getDB(t.Context())
	require.NoError(t, err)

	game := &schema.GameTable2{
		ID: uuid.New(), Name: "test game", VisibilityTypeID: 1,
	}
	require.NoError(t, db.Create(game).Error)
	t.Cleanup(func() {
		require.NoError(t, db.WithContext(context.Background()).Delete(game).Error)
	})

	now := time.Now().Truncate(time.Second)
	jobs := []*schema.GameCreatorJobTable{
		{ID: uuid.New(), DisplayName: "プログラマー", CreatedAt: now},
		{ID: uuid.New(), DisplayName: "デザイナー", CreatedAt: now.Add(-time.Hour)},
	}
	require.NoError(t, db.Create(jobs).Error)
	t.Cleanup(func() {
		require.NoError(t, db.WithContext(context.Background()).Delete(jobs).Error)
	})

	creators := []*schema.GameCreatorTable{
		{
			ID: uuid.New(), UserID: uuid.New(), UserName: "creator1", GameID: game.ID,
			CreatorJobs: []schema.GameCreatorJobTable{*jobs[0]},
		},
		{
			ID: uuid.New(), UserID: uuid.New(), UserName: "creator2", GameID: game.ID,
			CreatorJobs: []schema.GameCreatorJobTable{*jobs[0], *jobs[1]},
		},
		{ID: uuid.New(), UserID: uuid.New(), UserName: "creator3", GameID: game.ID},
	}
	require.NoError(t, db.Create(creators).Error)
	t.Cleanup(func() {
		require.NoError(t, db.WithContext(context.Background()).Select(clause.Associations).Delete(creators).Error)
	})

	repo := NewGameCreator(testDB)

	testCases := map[string]struct {
		creatorID values.GameCreatorID
		expected  []schema.GameCreatorJobTable
	}{
		"対象クリエイターのジョブを1件取得できる": {
			creatorID: values.GameCreatorID(creators[0].ID), expected: creators[0].CreatorJobs,
		},
		"対象クリエイターのジョブを複数件取得できる": {
			creatorID: values.GameCreatorID(creators[1].ID), expected: creators[1].CreatorJobs,
		},
		"ジョブがないクリエイターは空配列を返す": {
			creatorID: values.GameCreatorID(creators[2].ID),
		},
		"存在しないクリエイターIDは空配列を返す": {
			creatorID: values.NewGameCreatorID(),
		},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			jobs, err := repo.GetGameCreatorPresetJobsByCreatorID(t.Context(), testCase.creatorID)
			require.NoError(t, err)
			assert.NotNil(t, jobs)
			require.Len(t, jobs, len(testCase.expected))

			actualIDs := make([]uuid.UUID, 0, len(jobs))
			actualJobs := make(map[uuid.UUID]*domain.GameCreatorJob, len(jobs))
			for _, job := range jobs {
				actualIDs = append(actualIDs, uuid.UUID(job.GetID()))
				actualJobs[uuid.UUID(job.GetID())] = job
			}
			expectedIDs := make([]uuid.UUID, 0, len(testCase.expected))
			for _, expected := range testCase.expected {
				expectedIDs = append(expectedIDs, expected.ID)
			}
			require.ElementsMatch(t, expectedIDs, actualIDs)
			for _, expected := range testCase.expected {
				actual := actualJobs[expected.ID]
				assert.Equal(t, values.NewGameCreatorJobDisplayName(expected.DisplayName), actual.GetDisplayName())
				assert.WithinDuration(t, expected.CreatedAt, actual.GetCreatedAt(), time.Second)
			}
		})
	}
}

func TestGetGameCreatorCustomJobsByCreatorID(t *testing.T) {
	db, err := testDB.getDB(t.Context())
	require.NoError(t, err)

	game := &schema.GameTable2{
		ID: uuid.New(), Name: "test game", VisibilityTypeID: 1,
	}
	require.NoError(t, db.Create(game).Error)
	t.Cleanup(func() {
		require.NoError(t, db.WithContext(context.Background()).Delete(game).Error)
	})

	now := time.Now().Truncate(time.Second)

	customJobs := []*schema.GameCreatorCustomJobTable{
		{ID: uuid.New(), GameID: game.ID, DisplayName: "作曲者", CreatedAt: now},
		{ID: uuid.New(), GameID: game.ID, DisplayName: "ボーカル", CreatedAt: now.Add(-time.Hour)},
	}
	require.NoError(t, db.Create(customJobs).Error)
	t.Cleanup(func() {
		require.NoError(t, db.WithContext(context.Background()).Delete(customJobs).Error)
	})

	creators := []*schema.GameCreatorTable{
		{
			ID: uuid.New(), UserID: uuid.New(), UserName: "creator1", GameID: game.ID,
			CustomCreatorJobs: []schema.GameCreatorCustomJobTable{*customJobs[0]},
		},
		{
			ID: uuid.New(), UserID: uuid.New(), UserName: "creator2", GameID: game.ID,
			CustomCreatorJobs: []schema.GameCreatorCustomJobTable{*customJobs[0], *customJobs[1]},
		},
		{ID: uuid.New(), UserID: uuid.New(), UserName: "creator3", GameID: game.ID},
	}
	require.NoError(t, db.Create(creators).Error)
	t.Cleanup(func() {
		require.NoError(t, db.WithContext(context.Background()).Select(clause.Associations).Delete(creators).Error)
	})

	repo := NewGameCreator(testDB)

	testCases := map[string]struct {
		creatorID values.GameCreatorID
		expected  []schema.GameCreatorCustomJobTable
	}{
		"対象クリエイターのジョブを1件取得できる": {
			creatorID: values.GameCreatorID(creators[0].ID), expected: creators[0].CustomCreatorJobs,
		},
		"対象クリエイターのジョブを複数件取得できる": {
			creatorID: values.GameCreatorID(creators[1].ID), expected: creators[1].CustomCreatorJobs,
		},
		"ジョブがないクリエイターは空配列を返す": {
			creatorID: values.GameCreatorID(creators[2].ID),
		},
		"存在しないクリエイターIDは空配列を返す": {
			creatorID: values.NewGameCreatorID(),
		},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			jobs, err := repo.GetGameCreatorCustomJobsByCreatorID(t.Context(), testCase.creatorID)
			require.NoError(t, err)
			assert.NotNil(t, jobs)
			require.Len(t, jobs, len(testCase.expected))

			actualIDs := make([]uuid.UUID, 0, len(jobs))
			actualJobs := make(map[uuid.UUID]*domain.GameCreatorCustomJob, len(jobs))
			for _, job := range jobs {
				actualIDs = append(actualIDs, uuid.UUID(job.GetID()))
				actualJobs[uuid.UUID(job.GetID())] = job
			}
			expectedIDs := make([]uuid.UUID, 0, len(testCase.expected))
			for _, expected := range testCase.expected {
				expectedIDs = append(expectedIDs, expected.ID)
			}
			require.ElementsMatch(t, expectedIDs, actualIDs)
			for _, expected := range testCase.expected {
				actual := actualJobs[expected.ID]
				assert.Equal(t, values.NewGameCreatorJobDisplayName(expected.DisplayName), actual.GetDisplayName())
				assert.Equal(t, values.NewGameIDFromUUID(expected.GameID), actual.GetGameID())
				assert.WithinDuration(t, expected.CreatedAt, actual.GetCreatedAt(), time.Second)
			}
		})
	}
}

func TestGetGameCreatorPresetJobs(t *testing.T) {
	now := time.Now()
	job1 := &schema.GameCreatorJobTable{
		ID:          uuid.New(),
		DisplayName: "プログラマー",
		CreatedAt:   now,
	}
	job2 := &schema.GameCreatorJobTable{
		ID:          uuid.New(),
		DisplayName: "デザイナー",
		CreatedAt:   now,
	}

	testCases := map[string]struct {
		presetJobs []*schema.GameCreatorJobTable
		expected   []*domain.GameCreatorJob
		err        error
	}{
		"プリセットジョブが存在する場合は取得できる": {
			presetJobs: []*schema.GameCreatorJobTable{job1, job2},
			expected: []*domain.GameCreatorJob{
				domain.NewGameCreatorJob(
					values.GameCreatorJobID(job1.ID),
					values.GameCreatorJobDisplayName(job1.DisplayName),
					job1.CreatedAt,
				),
				domain.NewGameCreatorJob(
					values.GameCreatorJobID(job2.ID),
					values.GameCreatorJobDisplayName(job2.DisplayName),
					job2.CreatedAt,
				),
			},
		},
		"プリセットジョブが存在しない場合は空配列を返す": {
			presetJobs: []*schema.GameCreatorJobTable{},
			expected:   []*domain.GameCreatorJob{},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			db, err := testDB.getDB(t.Context())
			require.NoError(t, err)

			if len(testCase.presetJobs) > 0 {
				err = db.Create(testCase.presetJobs).Error
				require.NoError(t, err)
			}

			t.Cleanup(func() {
				db, err := testDB.getDB(context.Background())
				require.NoError(t, err)
				err = db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(testCase.presetJobs).Error
				require.NoError(t, err)
			})

			repo := NewGameCreator(testDB)

			jobs, err := repo.GetGameCreatorPresetJobs(t.Context())

			if testCase.err != nil {
				assert.ErrorIs(t, err, testCase.err)
				return
			}

			assert.NoError(t, err)
			assert.Len(t, jobs, len(testCase.expected))

			expectedMap := make(map[values.GameCreatorJobID]*domain.GameCreatorJob, len(testCase.expected))
			for _, job := range testCase.expected {
				expectedMap[job.GetID()] = job
			}

			for _, job := range jobs {
				expected, ok := expectedMap[job.GetID()]
				if !assert.Truef(t, ok, "unexpected job ID: %v", job.GetID()) {
					continue
				}
				assert.Equal(t, expected.GetDisplayName(), job.GetDisplayName())
				assert.WithinDuration(t, expected.GetCreatedAt(), job.GetCreatedAt(), time.Second)
			}
		})
	}
}

func TestGetGameCreatorCustomJobsByGameID(t *testing.T) {
	db, err := testDB.getDB(t.Context())
	require.NoError(t, err)

	now := time.Now()

	gameID1 := values.NewGameID()
	game1 := &schema.GameTable2{
		ID:               uuid.UUID(gameID1),
		Name:             "test game 1",
		VisibilityTypeID: 1,
	}
	gameID2 := values.NewGameID()
	game2 := &schema.GameTable2{
		ID:               uuid.UUID(gameID2),
		Name:             "test game 2",
		VisibilityTypeID: 1,
	}
	err = db.Create([]*schema.GameTable2{game1, game2}).Error
	require.NoError(t, err)
	t.Cleanup(func() {
		db, err := testDB.getDB(context.Background())
		require.NoError(t, err)
		err = db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&schema.GameTable2{}).Error
		require.NoError(t, err)
	})

	customJob1 := &schema.GameCreatorCustomJobTable{
		ID:          uuid.New(),
		DisplayName: "ボーカル",
		GameID:      uuid.UUID(gameID1),
		CreatedAt:   now,
	}
	customJob2 := &schema.GameCreatorCustomJobTable{
		ID:          uuid.New(),
		DisplayName: "作曲者",
		GameID:      uuid.UUID(gameID2),
		CreatedAt:   now,
	}
	customJob3 := &schema.GameCreatorCustomJobTable{
		ID:          uuid.New(),
		DisplayName: "イラストレーター",
		GameID:      uuid.UUID(gameID2),
		CreatedAt:   now,
	}

	testCases := map[string]struct {
		gameID     values.GameID
		customJobs []*schema.GameCreatorCustomJobTable
		expected   []*domain.GameCreatorCustomJob
		err        error
	}{
		"対象ゲームのカスタムジョブを1件取得できる": {
			gameID:     gameID1,
			customJobs: []*schema.GameCreatorCustomJobTable{customJob1, customJob2, customJob3},
			expected: []*domain.GameCreatorCustomJob{
				domain.NewGameCreatorCustomJob(
					values.GameCreatorJobID(customJob1.ID),
					values.GameCreatorJobDisplayName(customJob1.DisplayName),
					values.GameID(customJob1.GameID),
					customJob1.CreatedAt,
				),
			},
		},
		"対象ゲームのカスタムジョブを複数件取得できる": {
			gameID:     gameID2,
			customJobs: []*schema.GameCreatorCustomJobTable{customJob1, customJob2, customJob3},
			expected: []*domain.GameCreatorCustomJob{
				domain.NewGameCreatorCustomJob(
					values.GameCreatorJobID(customJob2.ID),
					values.GameCreatorJobDisplayName(customJob2.DisplayName),
					values.GameID(customJob2.GameID),
					customJob2.CreatedAt,
				),
				domain.NewGameCreatorCustomJob(
					values.GameCreatorJobID(customJob3.ID),
					values.GameCreatorJobDisplayName(customJob3.DisplayName),
					values.GameID(customJob3.GameID),
					customJob3.CreatedAt,
				),
			},
		},
		"対象ゲームにカスタムジョブが存在しない場合は空配列": {
			gameID:     gameID1,
			customJobs: []*schema.GameCreatorCustomJobTable{},
			expected:   []*domain.GameCreatorCustomJob{},
		},
		"gameIDが存在しない場合は空配列": {
			gameID:     values.NewGameID(),
			customJobs: []*schema.GameCreatorCustomJobTable{customJob1, customJob2, customJob3},
			expected:   []*domain.GameCreatorCustomJob{},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			db, err := testDB.getDB(t.Context())
			require.NoError(t, err)

			if len(testCase.customJobs) > 0 {
				err = db.Create(testCase.customJobs).Error
				require.NoError(t, err)
			}

			t.Cleanup(func() {
				db, err := testDB.getDB(context.Background())
				require.NoError(t, err)
				err = db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(testCase.customJobs).Error
				require.NoError(t, err)
			})

			repo := NewGameCreator(testDB)

			customJobs, err := repo.GetGameCreatorCustomJobsByGameID(t.Context(), testCase.gameID)

			if testCase.err != nil {
				assert.ErrorIs(t, err, testCase.err)
				return
			}

			assert.NoError(t, err)
			assert.Len(t, customJobs, len(testCase.expected))

			expectedMap := make(map[values.GameCreatorJobID]*domain.GameCreatorCustomJob, len(testCase.expected))
			for _, job := range testCase.expected {
				expectedMap[job.GetID()] = job
			}

			for _, job := range customJobs {
				expected, ok := expectedMap[job.GetID()]
				if !assert.Truef(t, ok, "unexpected custom job ID: %v", job.GetID()) {
					continue
				}
				assert.Equal(t, expected.GetDisplayName(), job.GetDisplayName())
				assert.Equal(t, expected.GetGameID(), job.GetGameID())
				assert.WithinDuration(t, expected.GetCreatedAt(), job.GetCreatedAt(), time.Second)
			}
		})
	}
}

func TestCreateGameCreatorCustomJobs(t *testing.T) {
	db, err := testDB.getDB(t.Context())
	require.NoError(t, err)

	now := time.Now()

	gameID1 := values.NewGameID()
	gameID2 := values.NewGameID()
	invalidGameID := values.NewGameID()

	games := []*schema.GameTable2{
		{
			ID:               uuid.UUID(gameID1),
			Name:             "クロノ・トリガーtest",
			VisibilityTypeID: 1,
		},
		{
			ID:               uuid.UUID(gameID2),
			Name:             "ポケモソ不思議のダンジョンtest",
			VisibilityTypeID: 1,
		},
	}
	err = db.Create(games).Error
	require.NoError(t, err)
	t.Cleanup(func() {
		db, err := testDB.getDB(context.Background())
		require.NoError(t, err)
		err = db.Session(&gorm.Session{AllowGlobalUpdate: true}).Where("id IN ?", []uuid.UUID{uuid.UUID(gameID1), uuid.UUID(gameID2)}).Delete(&schema.GameTable2{}).Error
		require.NoError(t, err)
	})

	jobID1 := values.NewGameCreatorJobID()
	jobID2 := values.NewGameCreatorJobID()
	jobIDFKFail := values.NewGameCreatorJobID()
	dupJobID := values.NewGameCreatorJobID()
	dupJobIDExtra := values.NewGameCreatorJobID()
	mixValidJobID := values.NewGameCreatorJobID()
	mixInvalidJobID := values.NewGameCreatorJobID()

	testCases := map[string]struct {
		addJobs         []*domain.GameCreatorCustomJob
		beforeJobs      []*schema.GameCreatorCustomJobTable
		wantDelta       int
		wantErr         error
		wantInsertedIDs []values.GameCreatorJobID
	}{
		"複数件のカスタムジョブを作成できる": {
			addJobs: []*domain.GameCreatorCustomJob{
				domain.NewGameCreatorCustomJob(
					jobID1,
					values.GameCreatorJobDisplayName("カスタムジョブご飯"),
					gameID1,
					now,
				),
				domain.NewGameCreatorCustomJob(
					jobID2,
					values.GameCreatorJobDisplayName("カスタムジョブおにぎり"),
					gameID2,
					now,
				),
			},
			beforeJobs: []*schema.GameCreatorCustomJobTable{
				{
					ID:          uuid.UUID(values.NewGameCreatorJobID()),
					DisplayName: "既存のカスタムジョブ",
					GameID:      uuid.UUID(gameID1),
					CreatedAt:   now.Add(-1 * time.Hour),
				},
			},
			wantDelta:       2,
			wantErr:         nil,
			wantInsertedIDs: []values.GameCreatorJobID{jobID1, jobID2},
		},
		"空配列を渡してもエラーにならない": {
			addJobs:    []*domain.GameCreatorCustomJob{},
			beforeJobs: []*schema.GameCreatorCustomJobTable{},
			wantDelta:  0,
			wantErr:    nil,
		},
		"nil入力でエラーにならない": {
			addJobs:    nil,
			beforeJobs: []*schema.GameCreatorCustomJobTable{},
			wantDelta:  0,
			wantErr:    nil,
		},
		"存在しないgame_idのジョブを作成するとエラーになる": {
			addJobs: []*domain.GameCreatorCustomJob{
				domain.NewGameCreatorCustomJob(
					jobIDFKFail,
					values.GameCreatorJobDisplayName("カスタムジョブ無効"),
					invalidGameID,
					now,
				),
			},
			beforeJobs:      []*schema.GameCreatorCustomJobTable{},
			wantDelta:       0,
			wantErr:         repository.ErrForeignKeyViolated,
			wantInsertedIDs: []values.GameCreatorJobID{},
		},
		"重複するIDのジョブを作成するとエラーになる": {
			addJobs: []*domain.GameCreatorCustomJob{
				domain.NewGameCreatorCustomJob(
					dupJobID,
					values.GameCreatorJobDisplayName("カスタムジョブご飯"),
					gameID1,
					now,
				),
				domain.NewGameCreatorCustomJob(
					dupJobID,
					values.GameCreatorJobDisplayName("カスタムジョブご飯(重複)"),
					gameID1,
					now,
				),
				domain.NewGameCreatorCustomJob(
					dupJobIDExtra,
					values.GameCreatorJobDisplayName("カスタムジョブおにぎり"),
					gameID2,
					now,
				),
			},
			beforeJobs:      []*schema.GameCreatorCustomJobTable{},
			wantDelta:       0,
			wantErr:         repository.ErrDuplicatedUniqueKey,
			wantInsertedIDs: []values.GameCreatorJobID{},
		},
		"有効ジョブと無効ジョブを同時に投入するとロールバック": {
			addJobs: []*domain.GameCreatorCustomJob{
				domain.NewGameCreatorCustomJob(
					mixValidJobID,
					values.GameCreatorJobDisplayName("カスタムジョブご飯"),
					gameID1,
					now,
				),
				domain.NewGameCreatorCustomJob(
					mixInvalidJobID,
					values.GameCreatorJobDisplayName("カスタムジョブ無効"),
					invalidGameID,
					now,
				),
			},
			beforeJobs:      []*schema.GameCreatorCustomJobTable{},
			wantDelta:       0,
			wantErr:         repository.ErrForeignKeyViolated,
			wantInsertedIDs: []values.GameCreatorJobID{},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			db, err := testDB.getDB(t.Context())
			require.NoError(t, err)

			if len(testCase.beforeJobs) > 0 {
				err = db.Create(testCase.beforeJobs).Error
				require.NoError(t, err)
			}
			t.Cleanup(func() {
				db, err := testDB.getDB(context.Background())
				require.NoError(t, err)
				err = db.Session(&gorm.Session{AllowGlobalUpdate: true}).Where("game_id IN ?", []uuid.UUID{uuid.UUID(gameID1), uuid.UUID(gameID2)}).Delete(&schema.GameCreatorCustomJobTable{}).Error
				require.NoError(t, err)
			})

			beforeCount := int64(len(testCase.beforeJobs))

			repo := NewGameCreator(testDB)
			err = repo.CreateGameCreatorCustomJobs(t.Context(), testCase.addJobs)

			if testCase.wantErr != nil {
				assert.ErrorIs(t, err, testCase.wantErr)
			} else {
				require.NoError(t, err)
			}

			var afterCount int64
			err = db.Model(&schema.GameCreatorCustomJobTable{}).
				Where("game_id IN ?", []uuid.UUID{uuid.UUID(gameID1), uuid.UUID(gameID2)}).
				Count(&afterCount).Error
			require.NoError(t, err)
			assert.Equal(t, beforeCount+int64(testCase.wantDelta), afterCount)

			if len(testCase.wantInsertedIDs) == 0 {
				return
			}
			wantIDs := make([]uuid.UUID, 0, len(testCase.wantInsertedIDs))
			for _, id := range testCase.wantInsertedIDs {
				wantIDs = append(wantIDs, uuid.UUID(id))
			}

			var insertedJobs []schema.GameCreatorCustomJobTable
			err = db.Where("id IN ?", wantIDs).Find(&insertedJobs).Error
			require.NoError(t, err)
			assert.Len(t, insertedJobs, len(testCase.wantInsertedIDs))

			expectedJobsMap := make(map[uuid.UUID]*domain.GameCreatorCustomJob, len(testCase.addJobs))
			for _, job := range testCase.addJobs {
				expectedJobsMap[uuid.UUID(job.GetID())] = job
			}
			for _, job := range insertedJobs {
				expected, ok := expectedJobsMap[job.ID]
				if !assert.Truef(t, ok, "unexpected ID inserted: %v", job.ID) {
					continue
				}
				assert.Equal(t, uuid.UUID(expected.GetID()), job.ID)
				assert.Equal(t, uuid.UUID(expected.GetGameID()), job.GameID)
				assert.Equal(t, string(expected.GetDisplayName()), job.DisplayName)
				assert.WithinDuration(t, expected.GetCreatedAt(), job.CreatedAt, time.Second)
			}
		})
	}
}

func TestCreateGameCreators(t *testing.T) {
	db, err := testDB.getDB(t.Context())
	require.NoError(t, err)

	now := time.Now()

	gameID := values.NewGameID()
	game := &schema.GameTable2{
		ID:               uuid.UUID(gameID),
		Name:             "Test Game",
		VisibilityTypeID: 1,
	}
	err = db.Create(game).Error
	require.NoError(t, err)
	t.Cleanup(func() {
		db, err := testDB.getDB(context.Background())
		require.NoError(t, err)
		err = db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&schema.GameTable2{}).Error
		require.NoError(t, err)
	})

	creator1 := domain.NewGameCreator(
		values.NewGameCreatorID(),
		values.NewTrapMemberID(uuid.New()),
		gameID,
		values.NewTrapMemberName("えびせん"),
		now,
	)
	creator2 := domain.NewGameCreator(
		values.NewGameCreatorID(),
		values.NewTrapMemberID(uuid.New()),
		gameID,
		values.NewTrapMemberName("ぽてと"),
		now.Add(1*time.Hour),
	)

	testCases := map[string]struct {
		addCreators       []*domain.GameCreator
		beforeCreators    []*schema.GameCreatorTable
		wantDeltaCreators int
		err               error
	}{
		"複数のゲームクリエイターを作成できる": {
			addCreators:       []*domain.GameCreator{creator1, creator2},
			beforeCreators:    []*schema.GameCreatorTable{},
			wantDeltaCreators: 2,
			err:               nil,
		},
		"空の配列を渡した場合は何もしない": {
			addCreators:       []*domain.GameCreator{},
			beforeCreators:    []*schema.GameCreatorTable{},
			wantDeltaCreators: 0,
			err:               nil,
		},
		"存在しないゲームIDのゲームクリエイターを作成しようとした場合はエラー": {
			addCreators: []*domain.GameCreator{
				domain.NewGameCreator(
					values.NewGameCreatorID(),
					values.NewTrapMemberID(uuid.New()),
					values.NewGameID(),
					values.NewTrapMemberName("存在しないゲームのクリエイター"),
					now,
				),
			},
			wantDeltaCreators: 0,
			err:               repository.ErrForeignKeyViolated,
		},
		"同一 gameID と userID の組み合わせで重複エラーが発生する": {
			addCreators: []*domain.GameCreator{
				domain.NewGameCreator(
					values.NewGameCreatorID(), // 新しいID
					creator1.GetUserID(),      // 既存と同じ userID
					creator1.GetGameID(),      // 既存と同じ gameID
					values.NewTrapMemberName("えびせんMk-2"),
					now,
				),
			},
			beforeCreators: []*schema.GameCreatorTable{
				{
					ID:        uuid.UUID(creator1.GetID()),
					UserID:    uuid.UUID(creator1.GetUserID()),
					UserName:  string(creator1.GetUserName()),
					GameID:    uuid.UUID(creator1.GetGameID()),
					CreatedAt: creator1.GetCreatedAt(),
				},
			},
			wantDeltaCreators: 0,
			err:               repository.ErrDuplicatedUniqueKey,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			db, err := testDB.getDB(t.Context())
			require.NoError(t, err)

			if len(testCase.beforeCreators) > 0 {
				err = db.Create(testCase.beforeCreators).Error
				require.NoError(t, err)
			}

			t.Cleanup(func() {
				db, err := testDB.getDB(context.Background())
				require.NoError(t, err)
				err = db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&schema.GameCreatorTable{}).Error
				require.NoError(t, err)
			})

			repo := NewGameCreator(testDB)

			err = repo.CreateGameCreators(t.Context(), testCase.addCreators)
			if testCase.err != nil {
				assert.ErrorIs(t, err, testCase.err)
			} else {
				assert.NoError(t, err)
			}

			var creators []*schema.GameCreatorTable
			err = db.Find(&creators).Error
			require.NoError(t, err)

			assert.Equal(t, testCase.wantDeltaCreators+len(testCase.beforeCreators), len(creators))

			actualByID := make(map[values.GameCreatorID]*schema.GameCreatorTable, len(creators))
			for _, c := range creators {
				actualByID[values.GameCreatorID(c.ID)] = c
			}

			beforeIDSet := make(map[values.GameCreatorID]bool, len(testCase.beforeCreators))
			for _, c := range testCase.beforeCreators {
				beforeID := values.GameCreatorID(c.ID)
				beforeIDSet[beforeID] = true
				actual, ok := actualByID[beforeID]
				require.Truef(t, ok, "beforeCreatorsのID %v が実際のcreatorsに存在しない", beforeID)
				assert.Equal(t, beforeID, values.GameCreatorID(actual.ID))
				assert.Equal(t, c.UserID, actual.UserID)
				assert.Equal(t, c.GameID, actual.GameID)
				assert.Equal(t, c.UserName, actual.UserName)
				assert.WithinDuration(t, c.CreatedAt, actual.CreatedAt, time.Second)
			}

			if testCase.err == nil {
				for _, c := range testCase.addCreators {
					actual, ok := actualByID[c.GetID()]
					if !assert.Truef(t, ok, "追加したゲームクリエイターのID %v が実際のcreatorsに存在しない", c.GetID()) {
						continue
					}
					assert.Equal(t, c.GetID(), values.GameCreatorID(actual.ID))
					assert.Equal(t, uuid.UUID(c.GetUserID()), actual.UserID)
					assert.Equal(t, uuid.UUID(c.GetGameID()), actual.GameID)
					assert.Equal(t, string(c.GetUserName()), actual.UserName)
					assert.WithinDuration(t, c.GetCreatedAt(), actual.CreatedAt, time.Second)
				}
			} else {
				for _, added := range testCase.addCreators {
					if _, existedBefore := beforeIDSet[added.GetID()]; existedBefore {
						continue
					}
					_, created := actualByID[added.GetID()]
					assert.Falsef(t, created, "unexpected creator created on error: %v", added.GetID())
				}
			}
		})
	}
}

func TestUpsertGameCreatorPresetJobsRelations(t *testing.T) {
	creatorID1 := uuid.New()
	creatorID2 := uuid.New()
	gameID1 := uuid.New()
	userID1 := uuid.New()
	userID2 := uuid.New()
	jobID1 := uuid.New()
	jobID2 := uuid.New()

	creator1 := schema.GameCreatorTable{
		ID:        creatorID1,
		UserID:    userID1,
		UserName:  "user1",
		GameID:    gameID1,
		CreatedAt: time.Now(),
		Game: schema.GameTable2{
			ID:               gameID1,
			Name:             "game1",
			VisibilityTypeID: 1,
		},
		CreatorJobs: []schema.GameCreatorJobTable{
			{
				ID:          jobID1,
				DisplayName: "job1",
				CreatedAt:   time.Now().Add(-time.Hour),
			},
		},
	}
	creator2 := schema.GameCreatorTable{
		ID:        creatorID2,
		UserID:    userID2,
		UserName:  "user2",
		GameID:    gameID1,
		CreatedAt: time.Now().Add(time.Hour),
		Game: schema.GameTable2{
			ID:               gameID1,
			Name:             "game1",
			VisibilityTypeID: 1,
		},
		CreatorJobs: []schema.GameCreatorJobTable{},
	}

	presetJob := schema.GameCreatorJobTable{
		ID:          jobID2,
		DisplayName: "preset job",
		CreatedAt:   time.Now(),
	}

	ctx := t.Context()
	db, err := testDB.getDB(ctx)
	require.NoError(t, err)
	err = db.Create(&presetJob).Error
	require.NoError(t, err)
	t.Cleanup(func() {
		db, err := testDB.getDB(context.Background())
		require.NoError(t, err)
		err = db.Unscoped().Delete(&presetJob).Error
		require.NoError(t, err)
	})

	testCases := map[string]struct {
		beforeCreatorPresetJobsRelations []schema.GameCreatorTable
		input                            map[values.GameCreatorID][]values.GameCreatorJobID
		afterCreatorPresetJobsRelations  []schema.GameCreatorTable
		err                              error
	}{
		"空のmapを渡した時、何も起きない": {
			beforeCreatorPresetJobsRelations: []schema.GameCreatorTable{creator1},
			afterCreatorPresetJobsRelations:  []schema.GameCreatorTable{creator1},
		},
		"jobの追加ができる": {
			beforeCreatorPresetJobsRelations: []schema.GameCreatorTable{creator1},
			input: map[values.GameCreatorID][]values.GameCreatorJobID{
				values.GameCreatorID(creatorID1): {values.GameCreatorJobID(jobID1), values.GameCreatorJobID(jobID2)},
			},
			afterCreatorPresetJobsRelations: []schema.GameCreatorTable{
				{
					ID:          creator1.ID,
					GameID:      creator1.GameID,
					UserID:      creator1.UserID,
					UserName:    creator1.UserName,
					CreatedAt:   creator1.CreatedAt,
					Game:        creator1.Game,
					CreatorJobs: append(creator1.CreatorJobs, presetJob),
				},
			},
		},
		"複数のcreatorのjobを追加できる": {
			beforeCreatorPresetJobsRelations: []schema.GameCreatorTable{creator1, creator2},
			input: map[values.GameCreatorID][]values.GameCreatorJobID{
				values.GameCreatorID(creatorID1): {values.GameCreatorJobID(jobID1), values.GameCreatorJobID(jobID2)},
				values.GameCreatorID(creatorID2): {values.GameCreatorJobID(jobID2)},
			},
			afterCreatorPresetJobsRelations: []schema.GameCreatorTable{
				{
					ID:          creator1.ID,
					GameID:      creator1.GameID,
					UserID:      creator1.UserID,
					UserName:    creator1.UserName,
					CreatedAt:   creator1.CreatedAt,
					Game:        creator1.Game,
					CreatorJobs: append(creator1.CreatorJobs, presetJob),
				},
				{
					ID:          creator2.ID,
					GameID:      creator2.GameID,
					UserID:      creator2.UserID,
					UserName:    creator2.UserName,
					CreatedAt:   creator2.CreatedAt,
					Game:        creator2.Game,
					CreatorJobs: []schema.GameCreatorJobTable{presetJob},
				},
			},
		},
		"存在しないjobを指定した場合ErrForeignKeyViolated": {
			beforeCreatorPresetJobsRelations: []schema.GameCreatorTable{creator1},
			input: map[values.GameCreatorID][]values.GameCreatorJobID{
				values.GameCreatorID(creatorID1): {values.GameCreatorJobID(jobID1), values.GameCreatorJobID(uuid.New())},
			},
			afterCreatorPresetJobsRelations: []schema.GameCreatorTable{creator1},
			err:                             repository.ErrForeignKeyViolated,
		},
		"存在しないcreatorを指定した場合ErrForeignKeyViolated": {
			beforeCreatorPresetJobsRelations: []schema.GameCreatorTable{creator1},
			input: map[values.GameCreatorID][]values.GameCreatorJobID{
				values.GameCreatorID(uuid.New()): {values.GameCreatorJobID(jobID1), values.GameCreatorJobID(jobID2)},
			},
			afterCreatorPresetJobsRelations: []schema.GameCreatorTable{creator1},
			err:                             repository.ErrForeignKeyViolated,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			db, err := testDB.getDB(ctx)
			require.NoError(t, err)

			if len(testCase.beforeCreatorPresetJobsRelations) > 0 {
				err = db.Create(testCase.beforeCreatorPresetJobsRelations).Error
				require.NoError(t, err)
			}
			if len(testCase.afterCreatorPresetJobsRelations) > 0 {
				t.Cleanup(func() {
					db, err := testDB.getDB(context.Background())
					require.NoError(t, err)
					err = db.Unscoped().Model(testCase.afterCreatorPresetJobsRelations).
						Association("CreatorJobs").Clear()
					require.NoError(t, err)
					err = db.Unscoped().Session(&gorm.Session{AllowGlobalUpdate: true}).
						Delete(testCase.afterCreatorPresetJobsRelations).Error
					require.NoError(t, err)
					err = db.Model(&schema.GameTable2{}).Unscoped().Session(&gorm.Session{AllowGlobalUpdate: true}).
						Delete(testCase.afterCreatorPresetJobsRelations).Error
					require.NoError(t, err)
				})
			}

			repo := NewGameCreator(testDB)

			err = repo.UpsertGameCreatorPresetJobsRelations(ctx, testCase.input)

			if testCase.err != nil {
				assert.ErrorIs(t, err, testCase.err)
				return
			}

			assert.NoError(t, err)

			var result []schema.GameCreatorTable
			err = db.Preload("Game").Preload("CreatorJobs").Order("created_at ASC").Find(&result).Error
			assert.NoError(t, err)

			assert.Len(t, result, len(testCase.afterCreatorPresetJobsRelations))
			for i, expected := range testCase.afterCreatorPresetJobsRelations {
				actual := result[i]
				assert.Equal(t, expected.ID, actual.ID)
				assert.Equal(t, expected.UserID, actual.UserID)
				assert.Equal(t, expected.UserName, actual.UserName)
				assert.WithinDuration(t, expected.CreatedAt, actual.CreatedAt, time.Second)

				assert.Len(t, actual.CreatorJobs, len(expected.CreatorJobs))
				slices.SortFunc(actual.CreatorJobs, func(job1, job2 schema.GameCreatorJobTable) int {
					return job1.CreatedAt.Compare(job2.CreatedAt)
				})
				for j, expectedJob := range expected.CreatorJobs {
					actualJob := actual.CreatorJobs[j]
					assert.Equal(t, expectedJob.ID, actualJob.ID)
					assert.Equal(t, expectedJob.DisplayName, actualJob.DisplayName)
					assert.WithinDuration(t, expectedJob.CreatedAt, actualJob.CreatedAt, time.Second)
				}
			}
		})
	}
}

func TestUpsertGameCreatorCustomJobsRelations(t *testing.T) {
	db, err := testDB.getDB(t.Context())
	require.NoError(t, err)

	game := schema.GameTable2{
		ID:               uuid.New(),
		Name:             "test game",
		VisibilityTypeID: 1,
	}
	require.NoError(t, db.Create(&game).Error)
	t.Cleanup(func() {
		require.NoError(t, db.WithContext(context.Background()).Unscoped().Delete(&game).Error)
	})

	customJob1 := schema.GameCreatorCustomJobTable{ID: uuid.New(), GameID: game.ID, DisplayName: "Custom Job 1"}
	customJob2 := schema.GameCreatorCustomJobTable{ID: uuid.New(), GameID: game.ID, DisplayName: "Custom Job 2"}
	customJobs := []schema.GameCreatorCustomJobTable{customJob1, customJob2}
	require.NoError(t, db.Create(&customJobs).Error)
	t.Cleanup(func() {
		require.NoError(t, db.WithContext(context.Background()).Delete(&customJobs).Error)
	})

	creator1 := schema.GameCreatorTable{
		ID:                uuid.New(),
		GameID:            game.ID,
		UserID:            uuid.New(),
		UserName:          "creator1",
		CustomCreatorJobs: []schema.GameCreatorCustomJobTable{customJob1},
	}
	creator2 := schema.GameCreatorTable{
		ID:       uuid.New(),
		GameID:   game.ID,
		UserID:   uuid.New(),
		UserName: "creator2",
	}
	creatorID1 := values.GameCreatorID(creator1.ID)
	creatorID2 := values.GameCreatorID(creator2.ID)
	jobID1 := values.GameCreatorJobID(customJob1.ID)
	jobID2 := values.GameCreatorJobID(customJob2.ID)

	type creatorCustomJobRelation struct {
		creatorID   uuid.UUID
		customJobID uuid.UUID
	}
	existingRelation := creatorCustomJobRelation{creatorID: creator1.ID, customJobID: customJob1.ID}

	testCases := map[string]struct {
		input         map[values.GameCreatorID][]values.GameCreatorJobID
		wantRelations []creatorCustomJobRelation
		wantErr       error
	}{
		"空のmapを渡した時、何も起きない": {
			wantRelations: []creatorCustomJobRelation{existingRelation},
		},
		"空のジョブ一覧を渡した時、何も起きない": {
			input:         map[values.GameCreatorID][]values.GameCreatorJobID{creatorID1: {}},
			wantRelations: []creatorCustomJobRelation{existingRelation},
		},
		"登録済みのジョブと重複するジョブを含めて複数のcreatorに追加できる": {
			input: map[values.GameCreatorID][]values.GameCreatorJobID{
				creatorID1: {jobID1, jobID2, jobID2},
				creatorID2: {jobID1},
			},
			wantRelations: []creatorCustomJobRelation{
				existingRelation,
				{creatorID: creator1.ID, customJobID: customJob2.ID},
				{creatorID: creator2.ID, customJobID: customJob1.ID},
			},
		},
		"存在しないジョブを指定した場合ErrForeignKeyViolated": {
			input: map[values.GameCreatorID][]values.GameCreatorJobID{
				creatorID1: {jobID2, values.NewGameCreatorJobID()},
			},
			wantRelations: []creatorCustomJobRelation{existingRelation},
			wantErr:       repository.ErrForeignKeyViolated,
		},
		"存在しないcreatorを指定した場合ErrForeignKeyViolated": {
			input: map[values.GameCreatorID][]values.GameCreatorJobID{
				values.NewGameCreatorID(): {jobID1},
			},
			wantRelations: []creatorCustomJobRelation{existingRelation},
			wantErr:       repository.ErrForeignKeyViolated,
		},
	}

	repo := NewGameCreator(testDB)
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			db, err := testDB.getDB(ctx)
			require.NoError(t, err)

			creators := []schema.GameCreatorTable{creator1, creator2}
			require.NoError(t, db.Create(&creators).Error)
			t.Cleanup(func() {
				require.NoError(t, db.WithContext(context.Background()).Select(clause.Associations).Delete(&creators).Error)
			})

			err = repo.UpsertGameCreatorCustomJobsRelations(ctx, testCase.input)
			if testCase.wantErr != nil {
				assert.ErrorIs(t, err, testCase.wantErr)
			} else {
				assert.NoError(t, err)
			}

			var result []schema.GameCreatorTable
			err = db.Preload("CustomCreatorJobs").Where("game_id = ?", game.ID).Find(&result).Error
			require.NoError(t, err)

			var relations []creatorCustomJobRelation
			for _, creator := range result {
				for _, job := range creator.CustomCreatorJobs {
					relations = append(relations, creatorCustomJobRelation{creatorID: creator.ID, customJobID: job.ID})
				}
			}
			assert.ElementsMatch(t, testCase.wantRelations, relations)
		})
	}
}

func TestDeleteGameCreator(t *testing.T) {
	creator1ID := uuid.New()
	game1ID := uuid.New()

	creator2ID := uuid.New()
	game2ID := uuid.New()

	game1 := schema.GameTable2{
		ID:               game1ID,
		Name:             "test game1",
		VisibilityTypeID: 1,
	}

	game2 := schema.GameTable2{
		ID:               game2ID,
		Name:             "test game2",
		VisibilityTypeID: 1,
	}

	job := schema.GameCreatorJobTable{
		ID:          uuid.New(),
		DisplayName: "test job",
		CreatedAt:   time.Now(),
	}

	creator1 := schema.GameCreatorTable{
		ID:        creator1ID,
		UserID:    uuid.New(),
		UserName:  "test user1",
		GameID:    game1ID,
		CreatedAt: time.Now(),
		Game:      game1,
	}

	creator2 := schema.GameCreatorTable{
		ID:          creator2ID,
		UserID:      uuid.New(),
		UserName:    "test user2",
		GameID:      game2ID,
		CreatedAt:   time.Now().Add(time.Hour),
		Game:        game2,
		CreatorJobs: []schema.GameCreatorJobTable{job},
	}

	testCases := map[string]struct {
		gameID         values.GameID
		creatorID      values.GameCreatorID
		wantCreatorIDs []uuid.UUID
		err            error
	}{
		"紐づいているjobが残っていない存在するcreatorを削除できる": {
			gameID:         values.GameID(game1ID),
			creatorID:      values.GameCreatorID(creator1ID),
			wantCreatorIDs: []uuid.UUID{creator2ID},
		},
		"紐づいているjobが残っている存在するcreatorを削除するとErrForeignKeyViolated": {
			gameID:         values.GameID(game2ID),
			creatorID:      values.GameCreatorID(creator2ID),
			wantCreatorIDs: []uuid.UUID{creator1ID, creator2ID},
			err:            repository.ErrForeignKeyViolated,
		},
		"存在しないcreatorを指定して削除するとErrNoRecordDeleted": {
			gameID:         values.GameID(game1ID),
			creatorID:      values.NewGameCreatorID(),
			wantCreatorIDs: []uuid.UUID{creator1ID, creator2ID},
			err:            repository.ErrNoRecordDeleted,
		},
		"存在しないgameIDを指定して削除するとErrNoRecordDeleted": {
			gameID:         values.NewGameID(),
			creatorID:      values.GameCreatorID(creator1ID),
			wantCreatorIDs: []uuid.UUID{creator1ID, creator2ID},
			err:            repository.ErrNoRecordDeleted,
		},
		"存在しないgameIDとcreatorIDを指定して削除するとErrNoRecordDeleted": {
			gameID:         values.NewGameID(),
			creatorID:      values.NewGameCreatorID(),
			wantCreatorIDs: []uuid.UUID{creator1ID, creator2ID},
			err:            repository.ErrNoRecordDeleted,
		},
		"gameIDとcreatorIDの存在しない組み合わせを指定して削除するとErrNoRecordDeleted": {
			gameID:         values.GameID(game2ID),
			creatorID:      values.GameCreatorID(creator1ID),
			wantCreatorIDs: []uuid.UUID{creator1ID, creator2ID},
			err:            repository.ErrNoRecordDeleted,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			db, err := testDB.getDB(ctx)
			require.NoError(t, err)

			t.Cleanup(func() {
				db, err := testDB.getDB(context.Background())
				require.NoError(t, err)
				err = db.Model(&creator2).
					Association("CreatorJobs").Clear()
				require.NoError(t, err)
				err = db.Unscoped().Session(&gorm.Session{AllowGlobalUpdate: true}).
					Delete(schema.GameCreatorTable{}).Error
				require.NoError(t, err)
				err = db.Unscoped().Session(&gorm.Session{AllowGlobalUpdate: true}).
					Delete(schema.GameTable2{}).Error
				require.NoError(t, err)
				err = db.Unscoped().Session(&gorm.Session{AllowGlobalUpdate: true}).
					Delete(schema.GameCreatorJobTable{}).Error
				require.NoError(t, err)
			})

			err = db.Create([]*schema.GameCreatorTable{&creator1, &creator2}).Error
			require.NoError(t, err)

			err = db.Model(&creator2).Association("CreatorJobs").Append(&job)
			require.NoError(t, err)

			repo := NewGameCreator(testDB)
			err = repo.DeleteGameCreator(ctx, testCase.gameID, testCase.creatorID)

			if testCase.err != nil {
				assert.ErrorIs(t, err, testCase.err)
			} else {
				assert.NoError(t, err)
			}

			var remainingCreatorIDs []uuid.UUID
			err = db.Model(&schema.GameCreatorTable{}).
				Pluck("id", &remainingCreatorIDs).Error
			require.NoError(t, err)
			assert.ElementsMatch(t, testCase.wantCreatorIDs, remainingCreatorIDs)
		})
	}
}

func TestDeleteGameCreatorCustomJobs(t *testing.T) {
	gameID := uuid.New()
	creatorID1 := uuid.New()
	creatorID2 := uuid.New()
	userID1 := uuid.New()
	userID2 := uuid.New()
	customJob1 := schema.GameCreatorCustomJobTable{ID: uuid.New(), GameID: gameID, DisplayName: "Custom Job 1"}
	customJob2 := schema.GameCreatorCustomJobTable{ID: uuid.New(), GameID: gameID, DisplayName: "Custom Job 2"}
	customJob3 := schema.GameCreatorCustomJobTable{ID: uuid.New(), GameID: gameID, DisplayName: "Custom Job 3"}

	newCreatorFixture := func(id, userID uuid.UUID, customJobs ...schema.GameCreatorCustomJobTable) schema.GameCreatorTable {
		return schema.GameCreatorTable{
			ID:                id,
			GameID:            gameID,
			UserID:            userID,
			UserName:          "Test User",
			CustomCreatorJobs: customJobs,
		}
	}

	// creator と custom job の紐づけを (creator ID, custom job ID) の組の一覧にする
	type creatorCustomJobRelation struct {
		creatorID   uuid.UUID
		customJobID uuid.UUID
	}
	toRelations := func(creators []schema.GameCreatorTable) []creatorCustomJobRelation {
		relations := []creatorCustomJobRelation{}
		for _, creator := range creators {
			for _, customJob := range creator.CustomCreatorJobs {
				relations = append(relations, creatorCustomJobRelation{creatorID: creator.ID, customJobID: customJob.ID})
			}
		}
		return relations
	}

	testCases := map[string]struct {
		beforeCreators []schema.GameCreatorTable
		creatorID      values.GameCreatorID
		afterCreators  []schema.GameCreatorTable
	}{
		"1つ削除できる": {
			beforeCreators: []schema.GameCreatorTable{newCreatorFixture(creatorID1, userID1, customJob1)},
			creatorID:      values.GameCreatorID(creatorID1),
			afterCreators:  []schema.GameCreatorTable{newCreatorFixture(creatorID1, userID1)},
		},
		"複数削除できる": {
			beforeCreators: []schema.GameCreatorTable{newCreatorFixture(creatorID1, userID1, customJob1, customJob2)},
			creatorID:      values.GameCreatorID(creatorID1),
			afterCreators:  []schema.GameCreatorTable{newCreatorFixture(creatorID1, userID1)},
		},
		"他のcreatorのcustom jobは削除しない": {
			beforeCreators: []schema.GameCreatorTable{
				newCreatorFixture(creatorID1, userID1, customJob1),
				newCreatorFixture(creatorID2, userID2, customJob3),
			},
			creatorID: values.GameCreatorID(creatorID1),
			afterCreators: []schema.GameCreatorTable{
				newCreatorFixture(creatorID1, userID1),
				newCreatorFixture(creatorID2, userID2, customJob3),
			},
		},
		"存在しないcreatorIDなら何も削除しない": {
			beforeCreators: []schema.GameCreatorTable{newCreatorFixture(creatorID1, userID1, customJob1)},
			creatorID:      values.NewGameCreatorID(),
			afterCreators:  []schema.GameCreatorTable{newCreatorFixture(creatorID1, userID1, customJob1)},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			db, err := testDB.getDB(ctx)
			require.NoError(t, err)

			require.NoError(t, db.Create(&schema.GameTable2{ID: gameID, VisibilityTypeID: 1}).Error)
			require.NoError(t, db.Create(testCase.beforeCreators).Error)
			t.Cleanup(func() {
				db, err := testDB.getDB(context.Background())
				require.NoError(t, err)
				err = db.Exec("DELETE FROM game_creator_custom_job_relations WHERE game_creator_id IN (SELECT id FROM game_creators WHERE game_id = ?)", gameID).Error
				require.NoError(t, err)
				require.NoError(t, db.Where("game_id = ?", gameID).Delete(&schema.GameCreatorTable{}).Error)
				require.NoError(t, db.Where("game_id = ?", gameID).Delete(&schema.GameCreatorCustomJobTable{}).Error)
				require.NoError(t, db.Unscoped().Delete(&schema.GameTable2{ID: gameID}).Error)
			})

			err = NewGameCreator(testDB).DeleteGameCreatorCustomJobs(ctx, testCase.creatorID)
			assert.NoError(t, err)

			var creators []schema.GameCreatorTable
			err = db.Preload("CustomCreatorJobs").Where("game_id = ?", gameID).Find(&creators).Error
			require.NoError(t, err)
			assert.ElementsMatch(t, toRelations(testCase.afterCreators), toRelations(creators))
		})
	}
}

func TestGetGameCreatorByID(t *testing.T) {
	db, err := testDB.getDB(t.Context())
	require.NoError(t, err)

	game := schema.GameTable2{
		ID: uuid.New(), Name: "game", VisibilityTypeID: 1,
	}
	require.NoError(t, db.Create(&game).Error)
	t.Cleanup(func() {
		require.NoError(t, db.WithContext(context.Background()).Delete(&game).Error)
	})

	creators := []schema.GameCreatorTable{
		{ID: uuid.New(), UserID: uuid.New(), GameID: game.ID, UserName: "user1", CreatedAt: time.Now().Add(-time.Hour)},
		{ID: uuid.New(), UserID: uuid.New(), GameID: game.ID, UserName: "user2", CreatedAt: time.Now()},
	}
	require.NoError(t, db.Create(&creators).Error)
	t.Cleanup(func() {
		require.NoError(t, db.WithContext(context.Background()).Delete(&creators).Error)
	})

	testCases := map[string]struct {
		creatorID values.GameCreatorID
		want      *domain.GameCreator
		wantErr   error
	}{
		"1件目のcreatorを取得できる": {creatorID: values.GameCreatorID(creators[0].ID), want: domain.NewGameCreator(
			values.GameCreatorID(creators[0].ID),
			values.NewTrapMemberID(creators[0].UserID),
			values.NewGameIDFromUUID(creators[0].GameID),
			values.NewTrapMemberName(creators[0].UserName),
			creators[0].CreatedAt,
		)},
		"2件目のcreatorを取得できる": {creatorID: values.GameCreatorID(creators[1].ID), want: domain.NewGameCreator(
			values.GameCreatorID(creators[1].ID),
			values.NewTrapMemberID(creators[1].UserID),
			values.NewGameIDFromUUID(creators[1].GameID),
			values.NewTrapMemberName(creators[1].UserName),
			creators[1].CreatedAt,
		)},
		"存在しないID": {creatorID: values.GameCreatorID(uuid.New()), wantErr: repository.ErrRecordNotFound},
		"ゼロ値のID":  {creatorID: values.GameCreatorID(uuid.Nil), wantErr: repository.ErrRecordNotFound},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {

			creatorRepository := NewGameCreator(testDB)

			ctx := t.Context()
			result, err := creatorRepository.GetGameCreatorByID(ctx, testCase.creatorID)
			if testCase.wantErr != nil {
				assert.ErrorIs(t, err, testCase.wantErr)
				assert.Nil(t, result)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, testCase.want, result)
		})
	}
}

func TestDeleteGameCreatorPresetJobs(t *testing.T) {
	gameID := uuid.New()
	creatorID1 := uuid.New()
	creatorID2 := uuid.New()
	userID1 := uuid.New()
	userID2 := uuid.New()
	presetJob1 := schema.GameCreatorJobTable{ID: uuid.New(), DisplayName: "Preset Job 1"}
	presetJob2 := schema.GameCreatorJobTable{ID: uuid.New(), DisplayName: "Preset Job 2"}
	presetJob3 := schema.GameCreatorJobTable{ID: uuid.New(), DisplayName: "Preset Job 3"}

	ctx := t.Context()
	db, err := testDB.getDB(ctx)
	require.NoError(t, err)
	err = db.Create([]schema.GameCreatorJobTable{presetJob1, presetJob2, presetJob3}).Error
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx := context.Background()
		db, err := testDB.getDB(ctx)
		require.NoError(t, err)

		err = db.Delete([]schema.GameCreatorJobTable{presetJob1, presetJob2, presetJob3}).Error
		require.NoError(t, err)
	})

	newCreatorFixture := func(id, userID uuid.UUID, presetJobs ...schema.GameCreatorJobTable) schema.GameCreatorTable {
		return schema.GameCreatorTable{
			ID:          id,
			GameID:      gameID,
			UserID:      userID,
			UserName:    "Test User",
			CreatorJobs: presetJobs,
		}
	}

	// creator と preset job の紐づけを (creator ID, preset job ID) の組の一覧にする
	type creatorPresetJobRelation struct {
		creatorID   uuid.UUID
		presetJobID uuid.UUID
	}
	toRelations := func(creators []schema.GameCreatorTable) []creatorPresetJobRelation {
		relations := []creatorPresetJobRelation{}
		for _, creator := range creators {
			for _, presetJob := range creator.CreatorJobs {
				relations = append(relations, creatorPresetJobRelation{creatorID: creator.ID, presetJobID: presetJob.ID})
			}
		}
		return relations
	}

	testCases := map[string]struct {
		beforeCreators []schema.GameCreatorTable
		creatorID      values.GameCreatorID
		afterCreators  []schema.GameCreatorTable
	}{
		"1つ削除できる": {
			beforeCreators: []schema.GameCreatorTable{newCreatorFixture(creatorID1, userID1, presetJob1)},
			creatorID:      values.GameCreatorID(creatorID1),
			afterCreators:  []schema.GameCreatorTable{newCreatorFixture(creatorID1, userID1)},
		},
		"複数削除できる": {
			beforeCreators: []schema.GameCreatorTable{newCreatorFixture(creatorID1, userID1, presetJob1, presetJob2)},
			creatorID:      values.GameCreatorID(creatorID1),
			afterCreators:  []schema.GameCreatorTable{newCreatorFixture(creatorID1, userID1)},
		},
		"他のcreatorのpreset jobは削除しない": {
			beforeCreators: []schema.GameCreatorTable{
				newCreatorFixture(creatorID1, userID1, presetJob1),
				newCreatorFixture(creatorID2, userID2, presetJob3),
			},
			creatorID: values.GameCreatorID(creatorID1),
			afterCreators: []schema.GameCreatorTable{
				newCreatorFixture(creatorID1, userID1),
				newCreatorFixture(creatorID2, userID2, presetJob3),
			},
		},
		"存在しないcreatorIDなら何も削除しない": {
			beforeCreators: []schema.GameCreatorTable{newCreatorFixture(creatorID1, userID1, presetJob1)},
			creatorID:      values.NewGameCreatorID(),
			afterCreators:  []schema.GameCreatorTable{newCreatorFixture(creatorID1, userID1, presetJob1)},
		},
	}

	require.NoError(t, db.Create(&schema.GameTable2{ID: gameID, VisibilityTypeID: 1}).Error)
	t.Cleanup(func() {
		ctx := context.Background()
		db, err := testDB.getDB(ctx)
		require.NoError(t, err)
		require.NoError(t, db.Unscoped().Delete(&schema.GameTable2{ID: gameID}).Error)
	})

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			db, err := testDB.getDB(ctx)
			require.NoError(t, err)

			require.NoError(t, db.Create(testCase.beforeCreators).Error)
			t.Cleanup(func() {
				db, err := testDB.getDB(context.Background())
				require.NoError(t, err)
				err = db.Exec("DELETE FROM game_creator_job_relations WHERE game_creator_id IN (SELECT id FROM game_creators WHERE game_id = ?)", gameID).Error
				require.NoError(t, err)
				require.NoError(t, db.Where("game_id = ?", gameID).Delete(&schema.GameCreatorTable{}).Error)
			})

			err = NewGameCreator(testDB).DeleteGameCreatorPresetJobs(ctx, testCase.creatorID)
			assert.NoError(t, err)

			var creators []schema.GameCreatorTable
			err = db.Preload("CreatorJobs").Where("game_id = ?", gameID).Find(&creators).Error
			require.NoError(t, err)
			assert.ElementsMatch(t, toRelations(testCase.afterCreators), toRelations(creators))
		})
	}
}
