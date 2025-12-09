package sharding

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	// 2. シャーディングキーとして使うフィールド
	UserID uint `gorm:"index;not null"` // 主キーではなく、インデックス付きのフィールドにする
	Name   string
	Email  string
}

// Test用
func (*User) TestInitData() []User {
	return []User{
		{UserID: 101, Name: "Alice", Email: "alice@example.com"},
		{UserID: 102, Name: "Bob", Email: "bob@example.com"},
		{UserID: 103, Name: "Carol", Email: "carol@example.com"},
		{UserID: 104, Name: "Dave", Email: "dave@example.com"},
	}
}
