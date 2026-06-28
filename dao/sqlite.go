package dao

import (
	"errors"
	"fmt"
	"github.com/glebarez/sqlite"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
	"h-ui/model/constant"
	"log"
	"os"
	"strings"
	"time"
)

var sqlInitStr = "CREATE TABLE IF NOT EXISTS account\n(\n    id             INTEGER PRIMARY KEY AUTOINCREMENT,\n    username       TEXT    NOT NULL UNIQUE DEFAULT '',\n    pass           TEXT    NOT NULL        DEFAULT '',\n    con_pass       TEXT    NOT NULL        DEFAULT '',\n    quota          INTEGER NOT NULL        DEFAULT 0,\n    download       INTEGER NOT NULL        DEFAULT 0,\n    upload         INTEGER NOT NULL        DEFAULT 0,\n    expire_time    INTEGER NOT NULL        DEFAULT 0,\n    kick_util_time INTEGER NOT NULL        DEFAULT 0,\n    device_no      INTEGER NOT NULL        DEFAULT 3,\n    role           TEXT    NOT NULL        DEFAULT 'user',\n    deleted        INTEGER NOT NULL        DEFAULT 0,\n    create_time    TIMESTAMP               DEFAULT CURRENT_TIMESTAMP,\n    update_time    TIMESTAMP               DEFAULT CURRENT_TIMESTAMP\n);\nALTER TABLE account\n    ADD COLUMN login_at INTEGER NOT NULL DEFAULT 0;\nALTER TABLE account\n    ADD COLUMN con_at INTEGER NOT NULL DEFAULT 0;\nALTER TABLE account\n    ADD COLUMN remark INTEGER NOT NULL DEFAULT '';\nCREATE INDEX IF NOT EXISTS account_deleted_index ON account (deleted);\nCREATE INDEX IF NOT EXISTS account_username_index ON account (username);\nCREATE INDEX IF NOT EXISTS account_con_pass_index ON account (con_pass);\nCREATE INDEX IF NOT EXISTS account_pass_index ON account (pass);\nINSERT INTO account (id, username, pass, con_pass, quota, download, upload, expire_time, device_no, role)\nSELECT 1 ,'sysadmin', '02f382b76ca1ab7aa06ab03345c7712fd5b971fb0c0f2aef98bac9cd', 'sysadmin.sysadmin', -1, 0, 0, 253370736000000, 6, 'admin'\n    WHERE NOT EXISTS (SELECT 1 FROM account WHERE id = 1);\nCREATE TABLE IF NOT EXISTS config\n(\n    id          INTEGER PRIMARY KEY AUTOINCREMENT,\n    key         TEXT NOT NULL UNIQUE DEFAULT '',\n    value       TEXT NOT NULL        DEFAULT '',\n    remark      TEXT NOT NULL        DEFAULT '',\n    create_time TIMESTAMP            DEFAULT CURRENT_TIMESTAMP,\n    update_time TIMESTAMP            DEFAULT CURRENT_TIMESTAMP\n);\nCREATE INDEX IF NOT EXISTS config_key_index ON config (key);\nINSERT INTO config (key, value, remark)\nSELECT 'H_UI_WEB_PORT', '8081', 'H UI Web Port'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'H_UI_WEB_PORT');\nINSERT INTO config (key, value, remark)\nSELECT 'H_UI_WEB_CONTEXT', '/', 'H UI Web Context'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'H_UI_WEB_CONTEXT');\nINSERT INTO config (key, value, remark)\nSELECT 'H_UI_CRT_PATH', '', 'H UI Crt File Path'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'H_UI_CRT_PATH');\nINSERT INTO config (key, value, remark)\nSELECT 'H_UI_KEY_PATH', '', 'H UI Key File Path'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'H_UI_KEY_PATH');\nINSERT INTO config (key, value, remark)\nSELECT 'JWT_SECRET', hex(randomblob(10)), 'JWT Secret'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'JWT_SECRET');\nINSERT INTO config (key, value, remark)\nSELECT 'HYSTERIA2_ENABLE', '0', 'Hysteria2 Switch'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'HYSTERIA2_ENABLE');\nINSERT INTO config (key, value, remark)\nSELECT 'HYSTERIA2_CONFIG', '', 'Hysteria2 Config'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'HYSTERIA2_CONFIG');\nINSERT INTO config (key, value, remark)\nSELECT 'HYSTERIA2_TRAFFIC_TIME', '1', 'Hysteria2 Traffic Time'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'HYSTERIA2_TRAFFIC_TIME');\nINSERT INTO config (key, value, remark)\nSELECT 'HYSTERIA2_CONFIG_REMARK', '', 'Hysteria2 Config Remark'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'HYSTERIA2_CONFIG_REMARK');\nINSERT INTO config (key, value, remark)\nSELECT 'HYSTERIA2_CONFIG_PORT_HOPPING', '', 'Hysteria2 Config Port Hopping'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'HYSTERIA2_CONFIG_PORT_HOPPING');\nINSERT INTO config (key, value, remark)\nSELECT 'RESET_TRAFFIC_CRON', '', 'Reset Traffic Cron'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'RESET_TRAFFIC_CRON');\nINSERT INTO config (key, value, remark)\nSELECT 'TELEGRAM_ENABLE', '0', 'Telegram Switch'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'TELEGRAM_ENABLE');\nINSERT INTO config (key, value, remark)\nSELECT 'TELEGRAM_TOKEN', '', 'Telegram Token'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'TELEGRAM_TOKEN');\nINSERT INTO config (key, value, remark)\nSELECT 'TELEGRAM_CHAT_ID', '', 'Telegram ChatId'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'TELEGRAM_CHAT_ID');\nINSERT INTO config (key, value, remark)\nSELECT 'TELEGRAM_LOGIN_JOB_ENABLE', '0', 'TELEGRAM LOGIN Notification'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'TELEGRAM_LOGIN_JOB_ENABLE');\nINSERT INTO config (key, value, remark)\nSELECT 'TELEGRAM_LOGIN_JOB_TEXT', '[time], [username] logged into the panel, IP address is [ip]', 'TELEGRAM LOGIN Notification Text'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'TELEGRAM_LOGIN_JOB_TEXT');\nINSERT INTO config (key, value, remark)\nSELECT 'CLASH_EXTENSION', '', 'Clash Subscription Extension'\n    WHERE NOT EXISTS (SELECT 1 FROM config WHERE key = 'CLASH_EXTENSION');"

var sqliteDB *gorm.DB

func InitSqliteDB() error {
	var err error
	sqliteDB, err = gorm.Open(sqlite.Open(fmt.Sprintf("%s%s", os.Getenv("HUI_DATA"), constant.SqliteDBPath)), &gorm.Config{
		TranslateError: true,
		Logger: logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags),
			logger.Config{
				SlowThreshold:             time.Second,
				LogLevel:                  logger.Silent,
				IgnoreRecordNotFoundError: true,
				ParameterizedQueries:      true,
				Colorful:                  false,
			},
		),
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
	})
	if err != nil {
		logrus.Errorf("sqlite open err: %v", err)
		return errors.New("sqlite open err")
	}
	return nil
}

func InitSql(port string) error {
	if err := InitSqliteDB(); err != nil {
		return err
	}
	if err := sqliteInit(sqlInitStr); err != nil {
		return err
	}
	if port != "" {
		var result string
		db, err := sqliteDB.DB()
		if err != nil {
			return err
		}
		if err := db.QueryRow("SELECT value from config where key = 'H_UI_WEB_PORT' limit 1").Scan(&result); err != nil {
			logrus.Errorf("sqlite exec err: %v", err)
			return errors.New("sqlite exec err")
		}

		if result == "8081" {
			if tx := sqliteDB.Exec("UPDATE config set value = ? where key = 'H_UI_WEB_PORT'", port); tx.Error != nil {
				logrus.Errorf("sqlite exec err: %v", tx.Error)
				return errors.New("sqlite exec err")
			}
		}
	}
	if err := applyDockerEnvConfig(port); err != nil {
		return err
	}
	return nil
}

func applyDockerEnvConfig(port string) error {
	configUpdates := map[string]string{}

	panelPort := firstEnv("HUI_WEB_PORT", "HUI_PANEL_PORT")
	if panelPort == "" {
		panelPort = port
	}
	if panelPort != "" {
		configUpdates["H_UI_WEB_PORT"] = panelPort
	}
	if value := os.Getenv("HUI_WEB_CONTEXT"); value != "" {
		configUpdates["H_UI_WEB_CONTEXT"] = value
	}
	if value := os.Getenv("SUBSCRIPTION_PUBLIC_HOST"); value != "" {
		configUpdates["SUBSCRIPTION_PUBLIC_HOST"] = value
	}
	if value := os.Getenv("SUBSCRIPTION_SNI"); value != "" {
		configUpdates["SUBSCRIPTION_SNI"] = value
	}
	if value := os.Getenv("SUBSCRIPTION_SKIP_CERT_VERIFY"); value != "" {
		configUpdates["SUBSCRIPTION_SKIP_CERT_VERIFY"] = normalizeBool(value)
	}
	if value := os.Getenv("HYSTERIA2_CONFIG_REMARK"); value != "" {
		configUpdates["HYSTERIA2_CONFIG_REMARK"] = value
	}
	if value := os.Getenv("HYSTERIA2_ENABLE"); value != "" {
		configUpdates["HYSTERIA2_ENABLE"] = normalizeBool(value)
	}
	for key, value := range configUpdates {
		if err := upsertConfigValue(key, value); err != nil {
			return err
		}
	}

	if normalizeBool(os.Getenv("HYSTERIA2_AUTO_CONFIG")) == "1" {
		hysteria2Config, err := configValue("HYSTERIA2_CONFIG")
		if err != nil {
			return err
		}
		if strings.TrimSpace(hysteria2Config) == "" || normalizeBool(os.Getenv("HYSTERIA2_FORCE_CONFIG")) == "1" {
			if err := applyHysteria2EnvConfig(panelPort); err != nil {
				return err
			}
		}
	}
	return nil
}

func applyHysteria2EnvConfig(panelPort string) error {
	if panelPort == "" {
		panelPort = "19867"
	}
	webContext := ""
	if value := os.Getenv("HUI_WEB_CONTEXT"); value != "" && value != "/" && strings.HasPrefix(value, "/") {
		webContext = value
	}
	listen := envOrDefault("HYSTERIA2_LISTEN", ":443")
	trafficStatsListen := envOrDefault("HYSTERIA2_TRAFFIC_STATS_LISTEN", "127.0.0.1:7654")
	certPath := envOrDefault("HYSTERIA2_TLS_CERT", "/h-ui/bin/selfsigned.crt")
	keyPath := envOrDefault("HYSTERIA2_TLS_KEY", "/h-ui/bin/selfsigned.key")
	authURL := fmt.Sprintf("http://127.0.0.1:%s%s/hui/hysteria2/auth", panelPort, webContext)

	jwtSecret, err := configValue("JWT_SECRET")
	if err != nil {
		return err
	}

	config := fmt.Sprintf(`listen: "%s"
tls:
    cert: "%s"
    key: "%s"
auth:
    type: http
    http:
        url: "%s"
        insecure: true
trafficStats:
    listen: "%s"
    secret: "%s"
`, listen, certPath, keyPath, authURL, trafficStatsListen, jwtSecret)

	if obfsPassword := os.Getenv("HYSTERIA2_OBFS_PASSWORD"); obfsPassword != "" {
		config += fmt.Sprintf(`obfs:
    type: salamander
    salamander:
        password: "%s"
`, obfsPassword)
	}
	if up := os.Getenv("HYSTERIA2_BANDWIDTH_UP"); up != "" {
		down := envOrDefault("HYSTERIA2_BANDWIDTH_DOWN", up)
		config += fmt.Sprintf(`bandwidth:
    up: "%s"
    down: "%s"
`, up, down)
	}

	if err := upsertConfigValue("HYSTERIA2_CONFIG", config); err != nil {
		return err
	}
	return upsertConfigValue("HYSTERIA2_ENABLE", normalizeBool(envOrDefault("HYSTERIA2_ENABLE", "1")))
}

func configValue(key string) (string, error) {
	var result string
	db, err := sqliteDB.DB()
	if err != nil {
		return "", err
	}
	if err := db.QueryRow("SELECT value FROM config WHERE key = ? LIMIT 1", key).Scan(&result); err != nil {
		logrus.Errorf("sqlite query config err: %v", err)
		return "", errors.New("sqlite query config err")
	}
	return result, nil
}

func upsertConfigValue(key string, value string) error {
	tx := sqliteDB.Exec(
		"INSERT INTO config (key, value, remark) VALUES (?, ?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value, update_time = CURRENT_TIMESTAMP",
		key,
		value,
		"Docker env override",
	)
	if tx.Error != nil {
		logrus.Errorf("sqlite upsert config err: %v", tx.Error)
		return errors.New("sqlite upsert config err")
	}
	return nil
}

func firstEnv(keys ...string) string {
	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			return value
		}
	}
	return ""
}

func envOrDefault(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func normalizeBool(value string) string {
	if value == "1" || strings.EqualFold(value, "true") || strings.EqualFold(value, "yes") || strings.EqualFold(value, "on") {
		return "1"
	}
	return "0"
}

func sqliteInit(sqlStr string) error {
	if sqliteDB != nil {
		sqls := strings.Split(strings.Replace(sqlStr, "\r\n", "\n", -1), ";\n")
		for _, s := range sqls {
			s = strings.TrimSpace(s)
			if s != "" {
				tx := sqliteDB.Exec(s)
				if tx.Error != nil && !strings.HasPrefix(tx.Error.Error(), "SQL logic error: duplicate column name") {
					logrus.Errorf("sqlite exec err: %v", tx.Error)
					return errors.New("sqlite exec err")
				}
			}
		}
	}
	return nil
}

func CloseSqliteDB() error {
	if sqliteDB != nil {
		db, err := sqliteDB.DB()
		if err != nil {
			logrus.Errorf("sqlite err: %v", err)
			return errors.New("sqlite err")
		}
		if err = db.Close(); err != nil {
			logrus.Errorf("sqlite close err: %v", err)
			return errors.New("sqlite close err")
		}
	}
	return nil
}

func Paginate(pageNum *int64, pageSize *int64) func(db *gorm.DB) *gorm.DB {
	var num int64 = 1
	var size int64 = 10
	if pageNum != nil && *pageNum > 0 {
		num = *pageNum
	}
	if pageSize != nil && *pageSize > 0 {
		size = *pageSize
	}
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset(int((num - 1) * size)).Limit(int(size))
	}
}
