package log

import (
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var logger *zap.SugaredLogger
var silent bool

// Init 初始化日志，日志文件按天写入 ~/.jvm/logs/
func Init(quiet bool) error {
	silent = quiet
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}

	logDir := filepath.Join(home, ".jvm", "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return err
	}

	now := time.Now()
	filename := now.Format("2006-01-02") + ".log"
	filePath := filepath.Join(logDir, filename)

	// 打开日志文件（追加模式）
	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}

	// Console encoder（人类可读，带颜色）
	consoleEnc := zapcore.NewConsoleEncoder(zapcore.EncoderConfig{
		TimeKey:        "time",
		EncodeTime:     zapcore.RFC3339TimeEncoder,
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stack",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalColorLevelEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	})

	// File encoder（结构化 JSON，带行号）
	fileEnc := zapcore.NewJSONEncoder(zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stack",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	})

	// Console: DEBUG 级别
	consoleCore := zapcore.NewCore(consoleEnc, zapcore.AddSync(os.Stdout), zapcore.DebugLevel)

	// File: INFO 级别（始终写入文件）
	fileCore := zapcore.NewCore(fileEnc, zapcore.AddSync(f), zapcore.InfoLevel)

	if silent {
		// 静默模式：只写入文件，不输出到控制台
		logger = zap.New(fileCore, zap.AddCaller()).Sugar()
	} else {
		// 正常模式：同时输出到控制台和文件
		combined := zapcore.NewTee(consoleCore, fileCore)
		logger = zap.New(combined, zap.AddCaller()).Sugar()
	}

	return nil
}

// Shutdown 关闭日志
func Shutdown() {
	if logger != nil {
		_ = logger.Desugar().Sync()
	}
}

// Debug 调试日志
func Debug(msg string, fields ...interface{}) {
	if logger != nil {
		logger.Debugf(msg, fields...)
	}
}

// Info 信息日志
func Info(msg string, fields ...interface{}) {
	if logger != nil {
		logger.Infof(msg, fields...)
	}
}

// Warn 警告日志
func Warn(msg string, fields ...interface{}) {
	if logger != nil {
		logger.Warnf(msg, fields...)
	}
}

// Error 错误日志
func Error(msg string, fields ...interface{}) {
	if logger != nil {
		logger.Errorf(msg, fields...)
	}
}

// Fatal 致命错误
func Fatal(msg string, fields ...interface{}) {
	if logger != nil {
		logger.Fatalf(msg, fields...)
	}
}
