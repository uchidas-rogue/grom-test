package service

import (
	"log"

	"github.com/uchidas-rogue/grom-test/server/model/global"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var MigrateGlobalModels = []interface{}{
	// 他のモデルがあればここに追加
	&global.Category{},
}

var Dns = "host=localhost user=postgres password=pswdTestpostgre dbname=postgres port=5432 sslmode=disable TimeZone=Asia/Tokyo"

// 確立されたGORMのデータベース接続インスタンスを保持
type GlobalDB struct {
	db *gorm.DB
}

func NewGlobalDB(logger logger.Interface) *GlobalDB {
	var db *gorm.DB
	var err error

	// グローバルDB
	db, err = gorm.Open(postgres.Open(Dns), &gorm.Config{
		// ログレベル設定やパフォーマンス向上のための設定をここに追加可能
		Logger: logger,
	})
	if err != nil {
		log.Fatalf("PostgreSQLへの接続に失敗しました: %v", err)
	}

	// グローバルDBの接続プール設定 (オプションだが推奨)
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("DBオブジェクトの取得に失敗しました: %v", err)
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	// sqlDB.SetConnMaxLifetime(time.Hour)

	// マイグレーションの実行
	if err := AutoMigrateGlobal(db); err != nil {
		log.Fatalf("グローバルDBのマイグレーションに失敗しました: %v", err)
	}

	log.Println("グローバルデータベース初期化、接続プールの設定が完了しました。")

	return &GlobalDB{db: db}
}

func (gd *GlobalDB) GetDB() *gorm.DB {
	return gd.db
}

// AutoMigrate: 定義されたモデルに基づいてテーブルを作成/更新します。
func AutoMigrateGlobal(dbInstance *gorm.DB) error {

	for _, m := range MigrateGlobalModels {
		if err := dbInstance.AutoMigrate(m); err != nil {
			return err
		}
		// GetInitData() メソッドを持つモデルか確認
		if initializer, ok := m.(interface{ GetInitData() any }); ok {
			// データの存在チェック
			var count int64
			// データが既に存在するかチェックする
			if err := dbInstance.Model(m).Limit(1).Count(&count).Error; err != nil {
				// カウント中にエラーが発生した場合は致命的
				log.Printf("モデル %T のデータ存在チェック中にエラーが発生: %v", m, err)
				return err
			}

			if count == 0 {
				// データが存在しない場合のみ挿入を実行
				log.Printf("モデル %T の初期データを挿入します", m)

				datas := initializer.GetInitData()
				if err := dbInstance.Create(datas).Error; err != nil {
					log.Printf("モデル %T の初期データ挿入中にエラーが発生: %v", m, err)
					return err
				}
				log.Printf("モデル %T の初期データを挿入しました", m)
			} else {
				// データが存在する場合はスキップ
				log.Printf("モデル %T のデータは既に存在するため、初期データ挿入をスキップします (Count: %d)", m, count)
			}
		}
	}
	return nil
}
