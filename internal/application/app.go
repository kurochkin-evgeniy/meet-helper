package application

import (
	"meet-helper/internal/adapters/pg"
	"meet-helper/internal/config"
	"meet-helper/internal/domain"
	"meet-helper/internal/worker"

	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	UserRepo       domain.UserRepository
	MeetingRepo    domain.MeetingRepository
	TaskRepo       domain.TaskRepository
	QARepo         domain.QARepository
	ApiKeyRepo     domain.ApiKeyRepository
	SpeechClient   domain.SpeechClient
	LLMClient      domain.LLMClient
	UserService    *UserService
	MeetingService *MeetingService
	TaskService    *TaskService
	ChatService    *ChatService
	Worker         *worker.Worker
	Pool           *pgxpool.Pool
	JobChan        chan int64
}

func New(cfg *config.Config, pool *pgxpool.Pool, speech domain.SpeechClient, llm domain.LLMClient) *App {
	userRepo := pg.NewUserRepo(pool)
	meetingRepo := pg.NewMeetingRepo(pool)
	taskRepo := pg.NewTaskRepo(pool, meetingRepo)
	qaRepo := pg.NewQARepo(pool)

	jobChan := make(chan int64, 100)

	w := worker.New(cfg, speech, llm, taskRepo, jobChan)

	apiKeyRepo := pg.NewApiKeyRepo(pool)

	app := &App{
		UserRepo:     userRepo,
		MeetingRepo:  meetingRepo,
		TaskRepo:     taskRepo,
		QARepo:       qaRepo,
		ApiKeyRepo:   apiKeyRepo,
		SpeechClient: speech,
		LLMClient:    llm,
		Pool:         pool,
		JobChan:      jobChan,
		Worker:       w,
	}

	app.UserService = &UserService{repo: userRepo}
	app.MeetingService = &MeetingService{
		repo:      meetingRepo,
		taskRepo:  taskRepo,
		jobChan:   jobChan,
		uploadDir: cfg.UploadDir,
	}
	app.TaskService = &TaskService{
		taskRepo:    taskRepo,
		meetingRepo: meetingRepo,
		jobChan:     jobChan,
	}
	app.ChatService = &ChatService{
		meetingRepo: meetingRepo,
		taskRepo:    taskRepo,
		qaRepo:      qaRepo,
		llm:         llm,
	}

	return app
}

func (a *App) StartWorker() {
	a.Worker.Start()
}

func (a *App) Shutdown() {
	a.Worker.Shutdown()
	a.Pool.Close()
}

func NewWithRepos(userRepo domain.UserRepository, meetingRepo domain.MeetingRepository, taskRepo domain.TaskRepository, qaRepo domain.QARepository, apiKeyRepo domain.ApiKeyRepository, speech domain.SpeechClient, llm domain.LLMClient, uploadDir string) *App {
	jobChan := make(chan int64, 100)

	app := &App{
		UserRepo:     userRepo,
		MeetingRepo:  meetingRepo,
		TaskRepo:     taskRepo,
		QARepo:       qaRepo,
		ApiKeyRepo:   apiKeyRepo,
		SpeechClient: speech,
		LLMClient:    llm,
		JobChan:      jobChan,
	}

	app.UserService = &UserService{repo: userRepo}
	app.MeetingService = &MeetingService{
		repo:      meetingRepo,
		taskRepo:  taskRepo,
		jobChan:   jobChan,
		uploadDir: uploadDir,
	}
	app.TaskService = &TaskService{
		taskRepo:    taskRepo,
		meetingRepo: meetingRepo,
		jobChan:     jobChan,
	}
	app.ChatService = &ChatService{
		meetingRepo: meetingRepo,
		taskRepo:    taskRepo,
		qaRepo:      qaRepo,
		llm:         llm,
	}

	return app
}
