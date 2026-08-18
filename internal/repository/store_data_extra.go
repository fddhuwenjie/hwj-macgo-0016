package repository

// 扩展 storeData 添加 Adjustments 字段
type _storeDataAlias struct{}

// 不能重新定义 struct，所以采用在 file_store.go 中新增字段的方法，这里通过嵌入方式略过，实际已在 file_store.go 中定义。
