package service

import (
	"log"
	"reflect"

	"github.com/uchidas-rogue/grom-test/server/model/sharding"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var MigrateShardingModels = []interface{}{
	&sharding.User{},
	&sharding.UserPost{},
	// 他のモデルがあればここに追加
}

var DnsList = []string{
	"host=localhost user=postgres password=pswdTestpostgre dbname=postgres0 port=5432 sslmode=disable TimeZone=Asia/Tokyo",
	"host=localhost user=postgres password=pswdTestpostgre dbname=postgres1 port=5432 sslmode=disable TimeZone=Asia/Tokyo",
	"host=localhost user=postgres password=pswdTestpostgre dbname=postgres2 port=5432 sslmode=disable TimeZone=Asia/Tokyo",
	"host=localhost user=postgres password=pswdTestpostgre dbname=postgres3 port=5432 sslmode=disable TimeZone=Asia/Tokyo",
}

// 確立されたGORMのデータベース接続インスタンスを保持
type ShardingDB struct {
	dbs []*gorm.DB
}

func NewShardingDB(logger logger.Interface) *ShardingDB {
	var dbs []*gorm.DB
	var err error

	for _, d := range DnsList {
		var shardDB *gorm.DB
		shardDB, err = gorm.Open(postgres.Open(d), &gorm.Config{
			Logger: logger,
		})
		if err != nil {
			log.Fatalf("PostgreSQLへの接続に失敗しました: %v", err)
		}

		// 接続プールの設定
		sqlDB, err := shardDB.DB()
		if err != nil {
			log.Fatalf("DBオブジェクトの取得に失敗しました: %v", err)
		}
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetMaxOpenConns(100)

		// マイグレーションの実行
		if err := AutoMigrateSharding(shardDB); err != nil {
			log.Fatalf("シャーディングDBのマイグレーションに失敗しました: %v", err)
		}

		dbs = append(dbs, shardDB)
	}

	log.Println("データベース初期化、接続プールの設定が完了しました。")

	return &ShardingDB{
		dbs: dbs,
	}
}

// ユーザーIDに基づいて適切なシャードDBを返す
func (s *ShardingDB) GetDBByUserID(userID int) *gorm.DB {
	if len(s.dbs) == 0 {
		return nil
	}
	idx := userID % len(s.dbs)
	return s.dbs[idx]
}

// 複数のユーザーIDに基づいてDBとユーザーIDのマッピングを返す
func (s *ShardingDB) GetDBMapByUserIDs(userIDs []int) map[*gorm.DB][]int {
	dbToUserIDsMap := make(map[*gorm.DB][]int)
	for _, userID := range userIDs {
		db := s.GetDBByUserID(userID)
		if db != nil {
			dbToUserIDsMap[db] = append(dbToUserIDsMap[db], userID)
		}
	}
	return dbToUserIDsMap
}

// 任意のstructからuser_idフィールドを取得し、対応するシャードDBを返す
func (s *ShardingDB) GetDBByStructWithUserID(obj any) *gorm.DB {
	// リフレクションでuser_idフィールドを取得
	val := reflect.ValueOf(obj)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		log.Printf("ERROR: Expected a struct but got %v", val.Kind())
		return nil
	}
	field := val.FieldByName("UserID")
	if !field.IsValid() || (field.Kind() != reflect.Uint && field.Kind() != reflect.Uint32 && field.Kind() != reflect.Uint64) {
		log.Printf("ERROR: user_id field is missing or not an unsigned integer type")
		return nil
	}
	userID := int(field.Uint())
	return s.GetDBByUserID(userID)
}

// 任意のstructからuser_idフィールドを取得し、対応するシャードDBを返す
func (s *ShardingDB) GetDBMapByStructsWithUserID(objs []any) map[*gorm.DB][]any {
	dbToObjsMap := make(map[*gorm.DB][]any)
	for _, obj := range objs {
		db := s.GetDBByStructWithUserID(obj)
		if db != nil {
			dbToObjsMap[db] = append(dbToObjsMap[db], obj)
		}
	}
	return dbToObjsMap
}

// AutoMigrate: 定義されたモデルに基づいてテーブルを作成/更新します。
func AutoMigrateSharding(dbInstance *gorm.DB) error {
	for _, m := range MigrateShardingModels {
		if err := dbInstance.AutoMigrate(m); err != nil {
			return err
		}
	}
	return nil
}
