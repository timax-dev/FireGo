package engine

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	gflowconfig "github.com/rulego/gflow-engine/config"
	"github.com/rulego/gflow-engine/service"

	"hotgo/addons/approval/components"
)

// Engine 审批引擎适配器（进程级单例，延迟幂等初始化）。
type Engine struct {
	WF service.WorkflowEngine
}

var (
	engineMu   sync.Mutex
	engineInst *Engine
)

// EnsureEngine 幂等初始化并返回 gflow-engine 实例。
// 自动解析 FireGo 当前数据库连接（支持 PG/MySQL 及 --fresh 副本库 DSN）。
func EnsureEngine(ctx context.Context) (*Engine, error) {
	engineMu.Lock()
	defer engineMu.Unlock()
	if engineInst != nil && engineInst.WF != nil && engineInst.WF.IsRunning() {
		return engineInst, nil
	}

	dbCfg, err := resolveDatabaseConfig(ctx)
	if err != nil {
		return nil, err
	}
	builder := service.NewWorkflowEngineBuilder().
		SetName("firego-approval").
		SetConfig(&gflowconfig.Config{
			Database: dbCfg,
		}).
		SetIdentityService(NewFireGoIdentityService()).
		SetIDGenerator(service.NewIDGenerator()).
		SetTaskEventListener(NewTaskEventListener()).
		SetCCTaskCreatedListener(NewCCTaskCreatedListener()).
		RequireIdentityService()

	engine, err := builder.Build()
	if err != nil {
		return nil, gerror.Wrap(err, "构建 gflow-engine 失败")
	}
	if err = engine.Start(ctx); err != nil {
		return nil, gerror.Wrap(err, "启动 gflow-engine 失败")
	}
	if err = components.RegisterFromEngineWithEngine(engine); err != nil {
		_ = engine.Stop(ctx)
		return nil, gerror.Wrap(err, "注册 gflow-engine 组件失败")
	}
	engineInst = &Engine{WF: engine}
	return engineInst, nil
}

// ResetEngine 停止并清空单例（测试/重连场景使用）。
func ResetEngine(ctx context.Context) {
	engineMu.Lock()
	defer engineMu.Unlock()
	if engineInst != nil && engineInst.WF != nil {
		_ = engineInst.WF.Stop(ctx)
	}
	engineInst = nil
}

// resolveDatabaseConfig 从 FireGo 当前活动 DB 配置解析 gflow 数据库配置。
func resolveDatabaseConfig(ctx context.Context) (*gflowconfig.DatabaseConfig, error) {
	conf := g.DB().GetConfig()
	if conf == nil {
		return nil, gerror.New("无法获取当前数据库配置")
	}
	driver := strings.ToLower(strings.TrimSpace(conf.Type))
	if driver == "" {
		if idx := strings.Index(conf.Link, ":"); idx > 0 {
			driver = strings.ToLower(conf.Link[:idx])
		}
	}
	host := conf.Host
	port := conf.Port
	user := conf.User
	pass := conf.Pass
	dbname := conf.Name

	var dsn string
	switch driver {
	case "pgsql", "postgres", "postgresql":
		driver = "postgres"
		if port == "" {
			port = "5432"
		}
		dsn = "host=" + host + " port=" + port + " user=" + user + " password=" + pass +
			" dbname=" + dbname + " sslmode=disable search_path=public,biz"
		if tz := conf.Timezone; tz != "" {
			dsn += " TimeZone=" + tz
		}
	case "mysql":
		if port == "" {
			port = "3306"
		}
		dsn = user + ":" + pass + "@tcp(" + host + ":" + port + ")/" + dbname +
			"?charset=utf8mb4&parseTime=True&loc=Local"
	default:
		return nil, gerror.Newf("审批引擎暂不支持的数据库类型：%s", driver)
	}
	if strings.TrimSpace(host) == "" || strings.TrimSpace(dbname) == "" {
		return nil, gerror.Newf("数据库连接信息不完整：host=%q dbname=%q", host, dbname)
	}
	_ = ctx
	return &gflowconfig.DatabaseConfig{
		Driver:          driver,
		Dsn:             dsn,
		MaxOpenConns:    20,
		MaxIdleConns:    5,
		ConnMaxLifetime: 30 * time.Minute,
	}, nil
}
