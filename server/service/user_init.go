package service

import (
	"log"

	"github.com/uchidas-rogue/grom-test/server/model/sharding"
)

// UserInitService: シャーディングされたUserモデルの初期化ロジックを持つサービス
type UserInitService struct {
	ShardDB *ShardingDB // 論理シャーディング接続
}

// NewUserInitService: UserInitServiceのコンストラクタ
func NewUserInitService(db *ShardingDB) *UserInitService {
	return &UserInitService{ShardDB: db}
}

// InitUsers: sharding.Userのテスト用初期データをシャーディングDBに挿入します。
func (s *UserInitService) InitUsers() error {
	// 挿入するデータリストを取得
	userModel := &sharding.User{}
	userInitDatas := userModel.TestInitData()

	log.Printf("sharding.User の初期データ (%d件) の挿入を開始します...", len(userInitDatas))

	anyDatas := make([]any, len(userInitDatas))
	for i, v := range userInitDatas {
		anyDatas[i] = v
	}

	resultRowsAffected := int64(0)
	dbMap := s.ShardDB.GetDBMapByStructsWithUserID(anyDatas)
	log.Printf("Inserting sharding.User initial data into shard DB...")

	for db, objs := range dbMap {

		users := make([]sharding.User, len(objs))
		for i, v := range objs {
			users[i] = v.(sharding.User)
		}

		result := db.Create(users)
		if result.Error != nil {
			log.Printf("ERROR: sharding.User の初期データ挿入に失敗しました: %v", result.Error)
			return result.Error
		}
		log.Printf("sharding.User の初期データ (%d件) を挿入しました。(shard)", result.RowsAffected)
		resultRowsAffected += result.RowsAffected
	}

	log.Printf("sharding.User の初期データ (%d件) を挿入しました。", resultRowsAffected)
	return nil
}
