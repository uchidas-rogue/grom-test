package sharding

import "gorm.io/gorm"

type UserPost struct {
	gorm.Model
	// シャーディングキーとして使うフィールド
	UserID uint `gorm:"index;not null"` // 主キーではなく、インデックス付きのフィールドにする
	PostID uint `gorm:"not null"`
	Title  string
	Body   string
}

// 初期データを返す関数を定義
func (*UserPost) GetInitData() []UserPost {
	return []UserPost{
		{UserID: 101, PostID: 1, Title: "First Post", Body: "This is the body of the first post."},
		{UserID: 102, PostID: 2, Title: "Second Post", Body: "This is the body of the second post."},
		{UserID: 103, PostID: 3, Title: "Third Post", Body: "This is the body of the third post."},
		{UserID: 104, PostID: 4, Title: "Fourth Post", Body: "This is the body of the fourth post."},
	}
}
