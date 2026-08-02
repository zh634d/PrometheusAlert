package main

import (
	"flag"
	"fmt"
	"os"
	"path"

	"PrometheusAlert/models"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/logs"
	"github.com/astaxie/beego/orm"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
)

func initDB() {
	dbDriver := beego.AppConfig.String("db_driver")
	switch dbDriver {
	case "mysql":
		orm.RegisterDriver("mysql", orm.DRMySQL)
		dataSource := beego.AppConfig.String("db_user") + ":" + beego.AppConfig.String("db_password") +
			"@tcp(" + beego.AppConfig.String("db_host") + ":" + beego.AppConfig.String("db_port") +
			")/" + beego.AppConfig.String("db_name") + "?charset=utf8mb4"
		orm.RegisterDataBase("default", "mysql", dataSource)
		orm.SetMaxIdleConns("default", 10)
		orm.SetMaxOpenConns("default", 10)
	case "postgres":
		orm.RegisterDriver("postgres", orm.DRPostgres)
		dataSource := "user=" + beego.AppConfig.String("db_user") +
			" password=" + beego.AppConfig.String("db_password") +
			" dbname=" + beego.AppConfig.String("db_name") +
			" host=" + beego.AppConfig.String("db_host") +
			" port=" + beego.AppConfig.String("db_port") + " sslmode=disable"
		orm.RegisterDataBase("default", "postgres", dataSource)
		orm.SetMaxIdleConns("default", 10)
		orm.SetMaxOpenConns("default", 10)
	default:
		DbName := "./db/PrometheusAlertDB.db"
		if _, err := os.Stat(DbName); os.IsNotExist(err) {
			os.MkdirAll(path.Dir(DbName), os.ModePerm)
			os.Create(DbName)
		}
		orm.RegisterDriver("db_driver", orm.DRSqlite)
		orm.RegisterDataBase("default", "sqlite3", DbName, 10)
	}
	orm.RegisterModel(new(models.PrometheusAlertDB), new(models.AlertRecord), new(models.AlertRouter), new(models.SysConfig))
	orm.RunSyncdb("default", false, true)
}

func main() {
	// 环境变量作为默认值，flag 可覆盖
	mode := flag.String("mode", envOr("MCP_MODE", "stdio"), "运行模式: stdio 或 http (环境变量: MCP_MODE)")
	addr := flag.String("addr", envOr("MCP_ADDR", ":9090"), "HTTP 模式监听地址 (环境变量: MCP_ADDR)")
	confPath := flag.String("conf", envOr("MCP_CONF", "conf/app.conf"), "配置文件路径 (环境变量: MCP_CONF)")
	flag.Parse()

	// 加载 beego 配置
	beego.LoadAppConfig("ini", *confPath)

	// 初始化日志
	logs.SetLogger("console")
	logs.Info("[mcp] 初始化数据库连接...")
	initDB()
	logs.Info("[mcp] 数据库初始化完成")

	// 创建 MCP Server
	s := NewAlertMCPServer()

	switch *mode {
	case "http":
		fmt.Fprintf(os.Stderr, "[mcp] HTTP 模式启动，监听 %s\n", *addr)
		if err := StartHTTPServer(s, *addr); err != nil {
			logs.Error("[mcp] HTTP server error:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "[mcp] stdio 模式启动\n")
		if err := StartStdioServer(s); err != nil {
			logs.Error("[mcp] stdio server error:", err)
			os.Exit(1)
		}
	}
}

// envOr 读取环境变量，为空则返回默认值
func envOr(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
