package app

import (
	"log"
	"os"
)

type AppRepositories struct {
	Conversation ConversationRepository
	Task         TaskRepository
	StateStore   *RuntimeStateStore
	Business     *BusinessStateStore
	Config       *ConfigStore
}

func BuildRepositories() (*AppRepositories, func(), error) {
	driver := envOr("APP_STORAGE_DRIVER", "json")

	switch driver {
	case "postgres":
		db, err := OpenPostgresFromEnv()
		if err != nil {
			return nil, nil, err
		}

		conversationRepo := NewPostgresConversationRepository(db)
		taskRepo := NewPostgresTaskRepository(db)
		if err := conversationRepo.Prepare(); err != nil {
			_ = db.Close()
			return nil, nil, err
		}
		if err := taskRepo.Prepare(); err != nil {
			_ = db.Close()
			return nil, nil, err
		}
		// 仅非 release(或显式开启)才写入演示会话/任务,避免生产 PG 首启被脏数据污染 /admin/tasks 与统计。
		if !IsReleaseEnv() || EnvBool("APP_SEED_DEMO_DATA", false) {
			if err := seedPostgresDemoData(db); err != nil {
				_ = db.Close()
				return nil, nil, err
			}
		}
		runtimeStateStore := NewPostgresRuntimeStateStore(db)
		if err := runtimeStateStore.Prepare(); err != nil {
			_ = db.Close()
			return nil, nil, err
		}
		configStore := NewConfigStoreWithDB(db)
		if err := configStore.Prepare(); err != nil {
			_ = db.Close()
			return nil, nil, err
		}

		log.Println("using postgres repositories")
		return &AppRepositories{
				Conversation: conversationRepo,
				Task:         taskRepo,
				StateStore:   runtimeStateStore,
				Business:     NewBusinessStateStore(runtimeStateStore).AttachTaskRepository(taskRepo),
				Config:       configStore,
			},
			func() { _ = db.Close() },
			nil
	default:
		log.Println("using local json repositories")
		runtimeStateStore := NewRuntimeStateStore()
		configStore := NewConfigStore()
		taskStore := NewTaskStore(runtimeStateStore)
		return &AppRepositories{
				Conversation: NewConversationStore(runtimeStateStore),
				Task:         taskStore,
				StateStore:   runtimeStateStore,
				Business:     NewBusinessStateStore(runtimeStateStore).AttachTaskRepository(taskStore),
				Config:       configStore,
			},
			func() {},
			nil
	}
}

func CurrentStorageDriver() string {
	value := os.Getenv("APP_STORAGE_DRIVER")
	if value == "" {
		return "json"
	}
	return value
}
