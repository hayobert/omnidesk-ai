package main

import (
	"database/sql"
	"fmt"

	commonconfig "github.com/hayobert/omnidesk-ai/internal/common/config"
	"github.com/hayobert/omnidesk-ai/internal/common/database"
	"github.com/hayobert/omnidesk-ai/internal/common/logger"
	commonredis "github.com/hayobert/omnidesk-ai/internal/common/redis"
	storagesvc "github.com/hayobert/omnidesk-ai/internal/common/storage"
	"github.com/hayobert/omnidesk-ai/internal/handler"
	"github.com/hayobert/omnidesk-ai/internal/logic"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// App 是唯一的进程级装配对象：只持有基础设施与 handler 实例，
// 请求作用域内的 Logic/repo 不在此预创建。
type App struct {
	Config  Config
	DB      *gorm.DB
	SQLDB   *sql.DB
	Redis   *redis.Client
	Log     *zap.Logger
	Storage *storagesvc.Storage

	Handlers
}

// Handlers 聚合 HTTP handlers，路由只从 App 读取。
type Handlers struct {
	metricsHandler      *handler.ObservabilityHandler
	authHandler         *handler.AuthHandler
	rbacHandler         *handler.RBACHandler
	memberHandler       *handler.MemberHandler
	customerHandler     *handler.CustomerHandler
	conversationHandler *handler.ConversationHandler
	channelHandler      *handler.ChannelHandler
	aiHandler           *handler.AIHandler
	ticketHandler       *handler.TicketHandler
	billingHandler      *handler.BillingHandler
	platformHandler     *handler.PlatformHandler
	crmHandler          *handler.CRMHandler
	realtimeHandler     *handler.RealtimeHandler
	knowledgeHandler    *handler.KnowledgeHandler
	supportopsHandler   *handler.SupportOpsHandler
	workflowHandler     *handler.WorkflowHandler
	analyticsHandler    *handler.AnalyticsHandler
	marketingHandler    *handler.MarketingHandler
	qualityHandler      *handler.QualityHandler
	settingsHandler     *handler.SettingsHandler
	integrationHandler  *handler.IntegrationHandler
	attachmentHandler   *handler.AttachmentHandler
}

// NewApp 只初始化进程级基础设施（DB/Redis/Storage/Log）与无依赖 handler；
// 业务依赖在请求时由中间件注入 context，并在构造失败时释放已创建资源。
func NewApp(cfg Config) (*App, error) {
	if err := logic.ValidateConfig(commonconfig.Config(cfg)); err != nil {
		return nil, err
	}
	log, err := logger.New(cfg.LogLevel, cfg.AppEnv)
	if err != nil {
		return nil, fmt.Errorf("initialize logger: %w", err)
	}

	var db *gorm.DB
	redisClient := commonredis.NewClient(commonredis.Options{
		Addr: cfg.RedisAddr, Password: cfg.RedisPassword, DB: cfg.RedisDB, ReadTimeout: cfg.RedisReadTimeout,
	})
	ready := false
	defer func() {
		if ready {
			return
		}
		_ = redisClient.Close()
		if db != nil {
			if sqlDB, dbErr := db.DB(); dbErr == nil {
				_ = sqlDB.Close()
			}
		}
		_ = log.Sync()
	}()

	db, err = database.Open(cfg)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("read sql database handle: %w", err)
	}
	storage, err := storagesvc.NewFromEnv()
	if err != nil {
		return nil, err
	}

	app := &App{
		Config: cfg, DB: db, SQLDB: sqlDB, Redis: redisClient, Log: log, Storage: storage,
	}
	app.Handlers = app.newHandlers()
	ready = true
	return app, nil
}

// newHandlers 只创建无依赖的 handler 实例；Logic 与 repo 由各请求按 context 自行构造。
func (a *App) newHandlers() Handlers {
	return Handlers{
		metricsHandler:      handler.NewObservabilityHandler(),
		authHandler:         handler.NewAuthHandler(),
		rbacHandler:         handler.NewRBACHandler(),
		memberHandler:       handler.NewMemberHandler(),
		customerHandler:     handler.NewCustomerHandler(),
		conversationHandler: handler.NewConversationHandler(),
		channelHandler:      handler.NewChannelHandler(),
		aiHandler:           handler.NewAIHandler(),
		ticketHandler:       handler.NewTicketHandler(),
		billingHandler:      handler.NewBillingHandler(),
		platformHandler:     handler.NewPlatformHandler(),
		crmHandler:          handler.NewCRMHandler(),
		realtimeHandler:     handler.NewRealtimeHandler(),
		knowledgeHandler:    handler.NewKnowledgeHandler(),
		supportopsHandler:   handler.NewSupportOpsHandler(),
		workflowHandler:     handler.NewWorkflowHandler(),
		analyticsHandler:    handler.NewAnalyticsHandler(),
		marketingHandler:    handler.NewMarketingHandler(),
		qualityHandler:      handler.NewQualityHandler(),
		settingsHandler:     handler.NewSettingsHandler(),
		integrationHandler:  handler.NewIntegrationHandler(),
		attachmentHandler:   handler.NewAttachmentHandler(),
	}
}

// Close releases process-level resources in reverse dependency order.
func (a *App) Close() {
	if a.Redis != nil {
		_ = a.Redis.Close()
	}
	if a.SQLDB != nil {
		_ = a.SQLDB.Close()
	}
	if a.Log != nil {
		_ = a.Log.Sync()
	}
}
