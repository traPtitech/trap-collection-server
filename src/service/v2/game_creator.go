package v2

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/traPtitech/trap-collection-server/src/domain"
	"github.com/traPtitech/trap-collection-server/src/domain/values"
	"github.com/traPtitech/trap-collection-server/src/repository"
	"github.com/traPtitech/trap-collection-server/src/service"
)

type GameCreator struct {
	gameCreatorRepo repository.GameCreator
	gameRepository  repository.GameV2
	db              repository.DB
	user            *User
}

func NewGameCreator(gameCreatorRepo repository.GameCreator, gameRepository repository.GameV2, db repository.DB, user *User) *GameCreator {
	return &GameCreator{
		gameCreatorRepo: gameCreatorRepo,
		gameRepository:  gameRepository,
		db:              db,
		user:            user,
	}
}

func (gc *GameCreator) GetGameCreators(ctx context.Context, gameID values.GameID) ([]*domain.GameCreatorWithJobs, error) {
	_, err := gc.gameRepository.GetGame(ctx, gameID, repository.LockTypeNone)
	if errors.Is(err, repository.ErrRecordNotFound) {
		return nil, service.ErrInvalidGameID
	}
	if err != nil {
		return nil, fmt.Errorf("get game: %w", err)
	}

	creators, err := gc.gameCreatorRepo.GetGameCreatorsByGameID(ctx, gameID)
	if err != nil {
		return nil, fmt.Errorf("get game creators by game id: %w", err)
	}

	return creators, nil
}

func (gc *GameCreator) GetGameCreatorJobs(ctx context.Context, gameID values.GameID) ([]*domain.GameCreatorJob, []*domain.GameCreatorCustomJob, error) {
	_, err := gc.gameRepository.GetGame(ctx, gameID, repository.LockTypeNone)
	if errors.Is(err, repository.ErrRecordNotFound) {
		return nil, nil, service.ErrInvalidGameID
	}
	if err != nil {
		return nil, nil, fmt.Errorf("get game: %w", err)
	}

	presetJobs, err := gc.gameCreatorRepo.GetGameCreatorPresetJobs(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("get game creator preset jobs: %w", err)
	}

	customJobs, err := gc.gameCreatorRepo.GetGameCreatorCustomJobsByGameID(ctx, gameID)
	if err != nil {
		return nil, nil, fmt.Errorf("get game creator custom jobs by game id: %w", err)
	}

	return presetJobs, customJobs, nil
}

func (gc *GameCreator) CreateGameCustomJob(ctx context.Context, gameID values.GameID, displayName values.GameCreatorJobDisplayName) (*domain.GameCreatorCustomJob, error) {
	var customJob *domain.GameCreatorCustomJob
	err := gc.db.Transaction(ctx, nil, func(ctx context.Context) error {
		_, err := gc.gameRepository.GetGame(ctx, gameID, repository.LockTypeRecord)
		if errors.Is(err, repository.ErrRecordNotFound) {
			return service.ErrInvalidGameID
		}
		if err != nil {
			return fmt.Errorf("get game: %w", err)
		}

		existingCustomJobs, err := gc.gameCreatorRepo.GetGameCreatorCustomJobsByGameID(ctx, gameID)
		if err != nil {
			return fmt.Errorf("get game creator custom jobs by game id: %w", err)
		}
		for _, existingCustomJob := range existingCustomJobs {
			if existingCustomJob.GetDisplayName() == displayName {
				return service.ErrDuplicateCustomJobDisplayName
			}
		}

		customJob = domain.NewGameCreatorCustomJob(
			values.NewGameCreatorJobID(),
			displayName,
			gameID,
			time.Now(),
		)
		err = gc.gameCreatorRepo.CreateGameCreatorCustomJobs(ctx, []*domain.GameCreatorCustomJob{customJob})
		if err != nil {
			return fmt.Errorf("create game creator custom job: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("transaction: %w", err)
	}

	return customJob, nil
}

func (gc *GameCreator) DeleteGameCreator(ctx context.Context, gameID values.GameID, creatorID values.GameCreatorID) error {
	err := gc.db.Transaction(ctx, nil, func(ctx context.Context) error {
		creator, err := gc.gameCreatorRepo.GetGameCreatorByID(ctx, creatorID)
		if errors.Is(err, repository.ErrRecordNotFound) {
			return service.ErrInvalidGameCreatorID
		}
		if err != nil {
			return fmt.Errorf("get game creator by id: %w", err)
		}

		if creator.GetGameID() != gameID {
			return service.ErrInvalidGameCreatorGamePair
		}

		err = gc.gameCreatorRepo.DeleteGameCreatorCustomJobs(ctx, creatorID)
		if err != nil {
			return fmt.Errorf("delete game creator custom jobs: %w", err)
		}
		err = gc.gameCreatorRepo.DeleteGameCreatorPresetJobs(ctx, creatorID)
		if err != nil {
			return fmt.Errorf("delete game creator preset jobs: %w", err)
		}

		err = gc.gameCreatorRepo.DeleteGameCreator(ctx, gameID, creatorID)
		if errors.Is(err, repository.ErrNoRecordDeleted) {
			// ここまでの処理で弾けているはずだが一応
			return service.ErrInvalidGameCreatorGamePair
		}
		if err != nil {
			return fmt.Errorf("delete game creator: %w", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("transaction: %w", err)
	}

	return nil
}

func (gc *GameCreator) CreateGameCreator(ctx context.Context, session *domain.OIDCSession, gameID values.GameID, userID values.TraPMemberID) (*domain.GameCreator, error) {
	users, err := gc.user.getAllUsers(ctx, session)
	if err != nil {
		return nil, fmt.Errorf("get all users: %w", err)
	}

	index := slices.IndexFunc(users, func(user *service.UserInfo) bool {
		return user.GetID() == userID
	})
	if index == -1 {
		return nil, service.ErrInvalidUserID
	}
	user := users[index]

	creator := domain.NewGameCreator(values.NewGameCreatorID(), userID, gameID, user.GetName(), time.Now())
	err = gc.db.Transaction(ctx, nil, func(ctx context.Context) error {
		_, err = gc.gameRepository.GetGame(ctx, gameID, repository.LockTypeRecord)
		if errors.Is(err, repository.ErrRecordNotFound) {
			return service.ErrInvalidGameID
		}
		if err != nil {
			return fmt.Errorf("get game: %w", err)
		}

		err = gc.gameCreatorRepo.CreateGameCreators(ctx, []*domain.GameCreator{creator})
		if errors.Is(err, repository.ErrDuplicatedUniqueKey) {
			return service.ErrDuplicateGameCreator
		}
		if err != nil {
			return fmt.Errorf("create game creator: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return creator, nil
}

func (gc *GameCreator) SetGameCreatorJobs(ctx context.Context, gameID values.GameID, creatorID values.GameCreatorID, jobIDs []values.GameCreatorJobID) error {
	err := gc.db.Transaction(ctx, nil, func(ctx context.Context) error {
		creator, err := gc.gameCreatorRepo.GetGameCreatorByID(ctx, creatorID)
		if errors.Is(err, repository.ErrRecordNotFound) {
			return service.ErrInvalidGameCreatorID
		}
		if err != nil {
			return fmt.Errorf("get game creator by id: %w", err)
		}

		if creator.GetGameID() != gameID {
			return service.ErrInvalidGameCreatorGamePair
		}

		jobIDsMap := make(map[values.GameCreatorJobID]struct{}, len(jobIDs))
		for _, jobID := range jobIDs {
			if _, duplicate := jobIDsMap[jobID]; duplicate {
				return service.ErrDuplicateGameCreatorJobID
			}
			jobIDsMap[jobID] = struct{}{}
		}

		allPresetJobs, err := gc.gameCreatorRepo.GetGameCreatorPresetJobs(ctx)
		if err != nil {
			return fmt.Errorf("get game creator preset jobs: %w", err)
		}
		allPresetJobIDsMap := make(map[values.GameCreatorJobID]struct{}, len(allPresetJobs))
		for _, job := range allPresetJobs {
			allPresetJobIDsMap[job.GetID()] = struct{}{}
		}

		allCustomJobs, err := gc.gameCreatorRepo.GetGameCreatorCustomJobsByGameID(ctx, gameID)
		if err != nil {
			return fmt.Errorf("get game creator custom jobs by game id: %w", err)
		}
		allCustomJobIDsMap := make(map[values.GameCreatorJobID]struct{}, len(allCustomJobs))
		for _, job := range allCustomJobs {
			allCustomJobIDsMap[job.GetID()] = struct{}{}
		}

		presetJobIDs, customJobIDs := make([]values.GameCreatorJobID, 0, len(jobIDs)), make([]values.GameCreatorJobID, 0, len(jobIDs))
		for _, jobID := range jobIDs {
			if _, isPreset := allPresetJobIDsMap[jobID]; isPreset {
				presetJobIDs = append(presetJobIDs, jobID)
			} else {
				if _, isCustom := allCustomJobIDsMap[jobID]; isCustom {
					customJobIDs = append(customJobIDs, jobID)
				} else {
					return service.ErrInvalidGameCreatorJobID
				}
			}
		}

		customJobs, err := gc.gameCreatorRepo.GetGameCreatorCustomJobsByCreatorID(ctx, creatorID)
		if err != nil {
			return fmt.Errorf("get game creator custom jobs by creator id: %w", err)
		}

		presetJobs, err := gc.gameCreatorRepo.GetGameCreatorPresetJobsByCreatorID(ctx, creatorID)
		if err != nil {
			return fmt.Errorf("get game creator preset jobs by creator id: %w", err)
		}

		deletingPresetJobIDs := make([]values.GameCreatorJobID, 0, len(presetJobs))
		for _, presetJob := range presetJobs {
			presetJobID := presetJob.GetID()
			if _, exists := jobIDsMap[presetJobID]; !exists {
				deletingPresetJobIDs = append(deletingPresetJobIDs, presetJobID)
			}
		}
		err = gc.gameCreatorRepo.DeleteGameCreatorPresetJobsByCreatorID(ctx, creatorID, deletingPresetJobIDs)
		if err != nil {
			return fmt.Errorf("delete game creator preset jobs by creator id: %w", err)
		}

		deletingCustomJobIDs := make([]values.GameCreatorJobID, 0, len(customJobs))
		for _, customJob := range customJobs {
			customJobID := customJob.GetID()
			if _, exists := jobIDsMap[customJobID]; !exists {
				deletingCustomJobIDs = append(deletingCustomJobIDs, customJobID)
			}
		}
		err = gc.gameCreatorRepo.DeleteGameCreatorCustomJobsByCreatorID(ctx, creatorID, deletingCustomJobIDs)
		if err != nil {
			return fmt.Errorf("delete game creator custom jobs by creator id: %w", err)
		}

		if err := gc.gameCreatorRepo.UpsertGameCreatorPresetJobsRelations(ctx, map[values.GameCreatorID][]values.GameCreatorJobID{
			creatorID: presetJobIDs,
		}); err != nil {
			if errors.Is(err, repository.ErrForeignKeyViolated) {
				return service.ErrInvalidPresetJobID
			}
			return fmt.Errorf("upsert game creator preset jobs relations: %w", err)
		}

		if err := gc.gameCreatorRepo.UpsertGameCreatorCustomJobsRelations(ctx, map[values.GameCreatorID][]values.GameCreatorJobID{
			creatorID: customJobIDs,
		}); err != nil {
			if errors.Is(err, repository.ErrForeignKeyViolated) {
				return service.ErrInvalidGameAndCustomJobPair
			}
			return fmt.Errorf("upsert game creator custom jobs relations: %w", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("transaction: %w", err)
	}

	return nil
}
