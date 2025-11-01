package main

import (
	"database/sql"
	"flag"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	dbPath := flag.String("db", "./data/users.db", "Path to database file")
	flag.Parse()

	log.Printf("开始修复版本名称...")
	log.Printf("数据库路径: %s", *dbPath)

	// 打开数据库连接
	db, err := sql.Open("sqlite3", *dbPath)
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	defer db.Close()

	// 统计需要修复的版本数量
	var emptyNameCount int
	err = db.QueryRow(`
		SELECT COUNT(*) 
		FROM history_versions 
		WHERE name IS NULL OR name = '' OR description IS NULL OR description = ''
	`).Scan(&emptyNameCount)

	if err != nil {
		log.Fatalf("查询失败: %v", err)
	}

	if emptyNameCount == 0 {
		log.Printf("✅ 所有版本都已有名称和描述，无需修复")
		return
	}

	log.Printf("发现 %d 个版本需要修复", emptyNameCount)

	// 将主记录的名称和描述复制到所有空白的版本记录
	result, err := db.Exec(`
		UPDATE history_versions
		SET 
			name = COALESCE(
				NULLIF(name, ''),
				(SELECT name FROM history WHERE id = history_versions.history_id),
				''
			),
			description = COALESCE(
				NULLIF(description, ''),
				(SELECT description FROM history WHERE id = history_versions.history_id),
				''
			)
		WHERE (name IS NULL OR name = '') OR (description IS NULL OR description = '')
	`)

	if err != nil {
		log.Fatalf("更新失败: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Fatalf("获取影响行数失败: %v", err)
	}

	log.Printf("✅ 成功修复 %d 个版本的名称和描述", rowsAffected)

	// 验证结果
	var stillEmptyCount int
	err = db.QueryRow(`
		SELECT COUNT(*) 
		FROM history_versions 
		WHERE (name IS NULL OR name = '') AND (description IS NULL OR description = '')
	`).Scan(&stillEmptyCount)

	if err != nil {
		log.Fatalf("验证失败: %v", err)
	}

	if stillEmptyCount > 0 {
		log.Printf("⚠️  仍有 %d 个版本没有名称和描述", stillEmptyCount)
	} else {
		log.Printf("🎉 所有版本都已有名称或描述")
	}

	// 显示修复后的统计
	var totalVersions, withName, withDesc int
	db.QueryRow(`SELECT COUNT(*) FROM history_versions`).Scan(&totalVersions)
	db.QueryRow(`SELECT COUNT(*) FROM history_versions WHERE name IS NOT NULL AND name != ''`).Scan(&withName)
	db.QueryRow(`SELECT COUNT(*) FROM history_versions WHERE description IS NOT NULL AND description != ''`).Scan(&withDesc)

	log.Printf("")
	log.Printf("===================")
	log.Printf("修复统计:")
	log.Printf("===================")
	log.Printf("总版本数: %d", totalVersions)
	log.Printf("有名称的: %d", withName)
	log.Printf("有描述的: %d", withDesc)
	log.Printf("")
	log.Printf("✅ 修复完成！")
}
