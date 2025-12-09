package service

import (
	"log"
	"os"
	"time"

	"gorm.io/gorm/logger"
)

func NewLogger() logger.Interface {
	// 新しいロガーを作成し、設定をカスタマイズ
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // 出力先とフォーマット
		logger.Config{
			SlowThreshold:             time.Second, // スロークエリの閾値 (例: 1秒以上)
			LogLevel:                  logger.Info, // ログレベルを 'Info' に設定 (SQLを出力) 👈 ここが最も重要
			IgnoreRecordNotFoundError: true,        // gorm.ErrRecordNotFound を無視
			Colorful:                  true,        // カラフルな出力 (ターミナルによる)
		},
	)
	return newLogger
}
