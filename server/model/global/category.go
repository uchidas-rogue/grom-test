package global

type Category struct {
	Name        string
	Description string
}

// 初期データを返す関数を定義
func (*Category) GetInitData() any {
	return []Category{
		{Name: "Technology", Description: "All about tech"},
		{Name: "Health", Description: "Health and wellness topics"},
		{Name: "Travel", Description: "Travel guides and tips"},
		{Name: "Food", Description: "Delicious recipes and food reviews"},
	}
}
