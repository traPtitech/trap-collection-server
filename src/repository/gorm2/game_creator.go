package gorm2

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/traPtitech/trap-collection-server/src/domain"
	"github.com/traPtitech/trap-collection-server/src/domain/values"
	"github.com/traPtitech/trap-collection-server/src/repository"
	"github.com/traPtitech/trap-collection-server/src/repository/gorm2/schema"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var _ repository.GameCreator = (*GameCreator)(nil)

type GameCreator struct {
	db *DB
}

func NewGameCreator(db *DB) *GameCreator {
	return &GameCreator{
		db: db,
	}
}

func (gc *GameCreator) GetGameCreatorsByGameID(ctx context.Context, gameID values.GameID) ([]*domain.GameCreatorWithJobs, error) {
	db, err := gc.db.getDB(ctx)
	if err != nil {
		return nil, fmt.Errorf("get db: %w", err)
	}

	var gameCreators []schema.GameCreatorTable
	err = db.Preload("CreatorJobs").
		Preload("CustomCreatorJobs").
		Where("game_creators.game_id = ?", uuid.UUID(gameID)).
		Order("game_creators.created_at ASC").
		Find(&gameCreators).Error
	if err != nil {
		return nil, fmt.Errorf("find game creators: %w", err)
	}

	result := make([]*domain.GameCreatorWithJobs, 0, len(gameCreators))
	for _, gc := range gameCreators {
		jobs := make([]*domain.GameCreatorJob, 0, len(gc.CreatorJobs))
		for _, job := range gc.CreatorJobs {
			jobs = append(jobs,
				domain.NewGameCreatorJob(
					values.GameCreatorJobID(job.ID),
					values.GameCreatorJobDisplayName(job.DisplayName),
					job.CreatedAt,
				))
		}
		customJobs := make([]*domain.GameCreatorCustomJob, 0, len(gc.CustomCreatorJobs))
		for _, job := range gc.CustomCreatorJobs {
			customJobs = append(customJobs,
				domain.NewGameCreatorCustomJob(values.GameCreatorJobID(job.ID),
					values.GameCreatorJobDisplayName(job.DisplayName),
					values.GameID(job.GameID),
					job.CreatedAt,
				))
		}

		result = append(result, domain.NewGameCreatorWithJobs(
			domain.NewGameCreator(
				values.GameCreatorID(gc.ID),
				values.TraPMemberID(gc.UserID),
				values.GameID(gc.GameID),
				values.TraPMemberName(gc.UserName),
				gc.CreatedAt),
			jobs,
			customJobs,
		))
	}

	return result, nil
}

func (gc *GameCreator) GetGameCreatorPresetJobs(ctx context.Context) ([]*domain.GameCreatorJob, error) {
	db, err := gc.db.getDB(ctx)
	if err != nil {
		return nil, fmt.Errorf("getDB: %w", err)
	}

	var presetJobs []schema.GameCreatorJobTable
	err = db.Find(&presetJobs).Error
	if err != nil {
		return nil, fmt.Errorf("find preset jobs: %w", err)
	}

	result := make([]*domain.GameCreatorJob, 0, len(presetJobs))
	for _, job := range presetJobs {
		result = append(result, domain.NewGameCreatorJob(
			values.GameCreatorJobID(job.ID),
			values.GameCreatorJobDisplayName(job.DisplayName),
			job.CreatedAt,
		))
	}

	return result, nil
}

func (gc *GameCreator) GetGameCreatorCustomJobsByGameID(ctx context.Context, gameID values.GameID) ([]*domain.GameCreatorCustomJob, error) {
	db, err := gc.db.getDB(ctx)
	if err != nil {
		return nil, fmt.Errorf("getDB: %w", err)
	}

	var customJobs []schema.GameCreatorCustomJobTable
	err = db.Where("game_id = ?", uuid.UUID(gameID)).Find(&customJobs).Error
	if err != nil {
		return nil, fmt.Errorf("find custom jobs: %w", err)
	}

	result := make([]*domain.GameCreatorCustomJob, 0, len(customJobs))
	for _, job := range customJobs {
		result = append(result, domain.NewGameCreatorCustomJob(
			values.GameCreatorJobID(job.ID),
			values.GameCreatorJobDisplayName(job.DisplayName),
			values.GameID(job.GameID),
			job.CreatedAt,
		))
	}

	return result, nil
}

func (gc *GameCreator) CreateGameCreatorCustomJobs(ctx context.Context, jobs []*domain.GameCreatorCustomJob) error {
	if len(jobs) == 0 {
		return nil
	}

	db, err := gc.db.getDB(ctx)
	if err != nil {
		return fmt.Errorf("get db: %w", err)
	}

	customJobs := make([]schema.GameCreatorCustomJobTable, 0, len(jobs))
	for _, job := range jobs {
		customJobs = append(customJobs, schema.GameCreatorCustomJobTable{
			ID:          uuid.UUID(job.GetID()),
			GameID:      uuid.UUID(job.GetGameID()),
			DisplayName: string(job.GetDisplayName()),
			CreatedAt:   job.GetCreatedAt(),
		})
	}

	err = db.Create(&customJobs).Error
	if err != nil {
		if mysqlErr, ok := errors.AsType[*mysql.MySQLError](err); ok {
			switch mysqlErr.Number {
			case 1452:
				return repository.ErrForeignKeyViolated
			case 1062:
				return repository.ErrDuplicatedUniqueKey
			}
		}
		return fmt.Errorf("create custom jobs: %w", err)
	}

	return nil
}

func (gc *GameCreator) CreateGameCreators(ctx context.Context, creators []*domain.GameCreator) error {
	if len(creators) == 0 {
		return nil
	}
	db, err := gc.db.getDB(ctx)
	if err != nil {
		return fmt.Errorf("get db: %w", err)
	}

	gameCreatorTable := make([]schema.GameCreatorTable, 0, len(creators))
	for _, creator := range creators {
		gameCreatorTable = append(gameCreatorTable, schema.GameCreatorTable{
			ID:        uuid.UUID(creator.GetID()),
			UserID:    uuid.UUID(creator.GetUserID()),
			GameID:    uuid.UUID(creator.GetGameID()),
			UserName:  string(creator.GetUserName()),
			CreatedAt: creator.GetCreatedAt(),
		})
	}

	err = db.Create(&gameCreatorTable).Error
	if err != nil {
		if mysqlErr, ok := errors.AsType[*mysql.MySQLError](err); ok {
			switch mysqlErr.Number {
			case 1452:
				return repository.ErrForeignKeyViolated
			case 1062:
				return repository.ErrDuplicatedUniqueKey
			}
		}
		return fmt.Errorf("create game creators: %w", err)
	}

	return nil
}

func (gc *GameCreator) UpsertGameCreatorPresetJobsRelations(ctx context.Context, creatorJobsRelations map[values.GameCreatorID][]values.GameCreatorJobID) error {
	if len(creatorJobsRelations) == 0 {
		return nil
	}

	db, err := gc.db.getDB(ctx)
	if err != nil {
		return fmt.Errorf("getDB: %w", err)
	}

	relationCount := 0
	for _, jobs := range creatorJobsRelations {
		relationCount += len(jobs)
	}

	relations := make([]map[string]any, 0, relationCount)
	for creatorID, jobs := range creatorJobsRelations {
		creatorUUID := uuid.UUID(creatorID)
		for _, job := range jobs {
			relations = append(relations, map[string]any{
				"game_creator_id": creatorUUID,
				"job_id":          uuid.UUID(job),
			})
		}
	}

	if len(relations) == 0 {
		return nil
	}

	err = db.Table("game_creator_job_relations").
		Clauses(&clause.OnConflict{
			// Create の引数に map を使って DoNothing を指定すると Gorm が無効な SQL を出力してくるので、DoUpdateで同じ値を設定する。
			// ON DUPLICATE KEY UPDATE `game_creator_id`=VALUES(`game_creator_id`)
			DoUpdates: clause.AssignmentColumns([]string{"game_creator_id"}),
		}).
		Create(&relations).Error
	if mysqlErr, ok := errors.AsType[*mysql.MySQLError](err); ok {
		if mysqlErr.Number == 1452 {
			return repository.ErrForeignKeyViolated
		}
	}
	if err != nil {
		return fmt.Errorf("create game creator job relations: %w", err)
	}

	return nil
}

func (gc *GameCreator) UpsertGameCreatorCustomJobsRelations(ctx context.Context, creatorJobsRelations map[values.GameCreatorID][]values.GameCreatorJobID) error {
	if len(creatorJobsRelations) == 0 {
		return nil
	}

	db, err := gc.db.getDB(ctx)
	if err != nil {
		return fmt.Errorf("getDB: %w", err)
	}

	relationCount := 0
	for _, jobs := range creatorJobsRelations {
		relationCount += len(jobs)
	}

	relations := make([]map[string]any, 0, relationCount)
	for creatorID, jobs := range creatorJobsRelations {
		creatorUUID := uuid.UUID(creatorID)
		for _, job := range jobs {
			relations = append(relations, map[string]any{
				"game_creator_id": creatorUUID,
				"custom_job_id":   uuid.UUID(job),
			})
		}
	}

	if len(relations) == 0 {
		return nil
	}

	err = db.Table("game_creator_custom_job_relations").
		Clauses(&clause.OnConflict{
			// Create の引数に map を使って DoNothing を指定すると Gorm が無効な SQL を出力してくるので、DoUpdateで同じ値を設定する。
			// ON DUPLICATE KEY UPDATE `game_creator_id`=VALUES(`game_creator_id`)
			DoUpdates: clause.AssignmentColumns([]string{"game_creator_id"}),
		}).
		Create(&relations).Error
	if mysqlErr, ok := errors.AsType[*mysql.MySQLError](err); ok {
		if mysqlErr.Number == 1452 {
			return repository.ErrForeignKeyViolated
		}
	}
	if err != nil {
		return fmt.Errorf("create game creator custom job relations: %w", err)
	}

	return nil
}

func (gc *GameCreator) GetGameCreatorByID(ctx context.Context, creatorID values.GameCreatorID) (*domain.GameCreator, error) {
	db, err := gc.db.getDB(ctx)
	if err != nil {
		return nil, fmt.Errorf("get db: %w", err)
	}

	var creator schema.GameCreatorTable
	if err := db.Where("id = ?", uuid.UUID(creatorID)).First(&creator).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrRecordNotFound
		}
		return nil, fmt.Errorf("get game creator: %w", err)
	}

	return domain.NewGameCreator(
		values.GameCreatorID(creator.ID),
		values.NewTrapMemberID(creator.UserID),
		values.NewGameIDFromUUID(creator.GameID),
		values.NewTrapMemberName(creator.UserName),
		creator.CreatedAt,
	), nil
}

func (gc *GameCreator) DeleteGameCreator(ctx context.Context, gameID values.GameID, creatorID values.GameCreatorID) error {
	db, err := gc.db.getDB(ctx)
	if err != nil {
		return fmt.Errorf("get db: %w", err)
	}

	result := db.Where("game_id = ? AND id = ?", uuid.UUID(gameID), uuid.UUID(creatorID)).
		Delete(&schema.GameCreatorTable{})

	if result.Error != nil {
		if mysqlErr, ok := errors.AsType[*mysql.MySQLError](result.Error); ok {
			if mysqlErr.Number == 1451 {
				return repository.ErrForeignKeyViolated
			}
		}
		return fmt.Errorf("delete game creator: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return repository.ErrNoRecordDeleted
	}

	return nil
}

func (gc *GameCreator) DeleteGameCreatorCustomJobs(ctx context.Context, creatorID values.GameCreatorID) error {
	db, err := gc.db.getDB(ctx)
	if err != nil {
		return fmt.Errorf("get db: %w", err)
	}

	err = db.Model(&schema.GameCreatorTable{ID: uuid.UUID(creatorID)}).
		Association("CustomCreatorJobs").Clear()
	if err != nil {
		return fmt.Errorf("delete game creator custom jobs: %w", err)
	}

	return nil
}

func (gc *GameCreator) DeleteGameCreatorPresetJobs(ctx context.Context, creatorID values.GameCreatorID) error {
	db, err := gc.db.getDB(ctx)
	if err != nil {
		return fmt.Errorf("get db: %w", err)
	}

	err = db.Model(&schema.GameCreatorTable{ID: uuid.UUID(creatorID)}).
		Association("CreatorJobs").Clear()
	if err != nil {
		return fmt.Errorf("delete game creator preset jobs: %w", err)
	}

	return nil
}

func (gc *GameCreator) GetGameCreatorPresetJobsByCreatorID(ctx context.Context, creatorID values.GameCreatorID) ([]*domain.GameCreatorJob, error) {
	db, err := gc.db.getDB(ctx)
	if err != nil {
		return nil, fmt.Errorf("get db: %w", err)
	}

	creator := schema.GameCreatorTable{ID: uuid.UUID(creatorID)}
	err = db.Model(&creator).Association("CreatorJobs").Find(&creator.CreatorJobs)
	if err != nil {
		return nil, fmt.Errorf("get game creator preset jobs: %w", err)
	}

	creatorJobs := make([]*domain.GameCreatorJob, 0, len(creator.CreatorJobs))
	for _, job := range creator.CreatorJobs {
		creatorJobs = append(creatorJobs, domain.NewGameCreatorJob(
			values.GameCreatorJobID(job.ID),
			values.NewGameCreatorJobDisplayName(job.DisplayName),
			job.CreatedAt,
		))
	}

	return creatorJobs, nil
}

func (gc *GameCreator) GetGameCreatorCustomJobsByCreatorID(ctx context.Context, creatorID values.GameCreatorID) ([]*domain.GameCreatorCustomJob, error) {
	db, err := gc.db.getDB(ctx)
	if err != nil {
		return nil, fmt.Errorf("get db: %w", err)
	}

	creator := schema.GameCreatorTable{ID: uuid.UUID(creatorID)}
	err = db.Model(&creator).Association("CustomCreatorJobs").Find(&creator.CustomCreatorJobs)
	if err != nil {
		return nil, fmt.Errorf("get game creator custom jobs: %w", err)
	}

	creatorJobs := make([]*domain.GameCreatorCustomJob, 0, len(creator.CustomCreatorJobs))
	for _, job := range creator.CustomCreatorJobs {
		creatorJobs = append(creatorJobs, domain.NewGameCreatorCustomJob(
			values.GameCreatorJobID(job.ID),
			values.NewGameCreatorJobDisplayName(job.DisplayName),
			values.GameID(job.GameID),
			job.CreatedAt,
		))
	}

	return creatorJobs, nil
}

func (gc *GameCreator) DeleteGameCreatorPresetJobsByCreatorID(_ context.Context, _ values.GameCreatorID, _ []values.GameCreatorJobID) error {
	return nil
}

func (gc *GameCreator) DeleteGameCreatorCustomJobsByCreatorID(_ context.Context, _ values.GameCreatorID, _ []values.GameCreatorJobID) error {
	return nil
}
