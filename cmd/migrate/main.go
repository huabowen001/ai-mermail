package main

import (
	"database/sql"
	"flag"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/mattn/go-sqlite3"
	"github.com/tomwright/mermaid-server/internal"
)

func main() {
	inPath := flag.String("in", "./in", "Path to the in directory")
	outPath := flag.String("out", "./out", "Path to the out directory")
	dbPath := flag.String("db", "./data/users.db", "Path to database file")
	flag.Parse()

	log.Printf("开始迁移文件到数据库...")
	log.Printf("输入目录: %s", *inPath)
	log.Printf("输出目录: %s", *outPath)
	log.Printf("数据库路径: %s", *dbPath)

	// 确保数据库目录存在
	dbDir := filepath.Dir(*dbPath)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		log.Fatalf("创建数据库目录失败: %v", err)
	}

	// 打开数据库连接
	db, err := sql.Open("sqlite3", *dbPath)
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	defer db.Close()

	// 初始化图表存储
	storage, err := internal.NewDiagramStorage(db)
	if err != nil {
		log.Fatalf("初始化图表存储失败: %v", err)
	}

	// 读取in目录中的所有.mmd文件
	inFiles, err := filepath.Glob(filepath.Join(*inPath, "*.mmd"))
	if err != nil {
		log.Fatalf("读取输入目录失败: %v", err)
	}

	if len(inFiles) == 0 {
		log.Printf("没有找到需要迁移的文件")
		return
	}

	log.Printf("找到 %d 个文件需要迁移", len(inFiles))

	migratedCount := 0
	skippedCount := 0
	errorCount := 0

	for _, inFile := range inFiles {
		// 获取文件名（不含路径）
		fileName := filepath.Base(inFile)
		// 提取ID（移除.mmd扩展名）
		fileID := strings.TrimSuffix(fileName, ".mmd")

		// 读取描述文件
		description, err := ioutil.ReadFile(inFile)
		if err != nil {
			log.Printf("⚠️  跳过 %s: 无法读取描述文件: %v", fileID, err)
			errorCount++
			continue
		}

		// 确定图片类型
		imageType := "svg"
		if strings.HasSuffix(fileID, "png") {
			imageType = "png"
			// 修正ID（移除类型后缀）
			fileID = strings.TrimSuffix(fileID, "png")
		} else if strings.HasSuffix(fileID, "svg") {
			fileID = strings.TrimSuffix(fileID, "svg")
		}

		// 构建输出文件路径
		outFile := filepath.Join(*outPath, fileID+"."+imageType)

		// 检查输出文件是否存在
		if _, err := os.Stat(outFile); os.IsNotExist(err) {
			log.Printf("⚠️  跳过 %s: 输出文件不存在", fileID)
			skippedCount++
			continue
		}

		// 读取图片数据
		imageData, err := ioutil.ReadFile(outFile)
		if err != nil {
			log.Printf("⚠️  跳过 %s: 无法读取图片文件: %v", fileID, err)
			errorCount++
			continue
		}

		// 检查数据库中是否已存在
		exists, err := storage.Exists(fileID)
		if err != nil {
			log.Printf("⚠️  跳过 %s: 检查数据库失败: %v", fileID, err)
			errorCount++
			continue
		}

		if exists {
			log.Printf("⏭️  跳过 %s: 已存在于数据库中", fileID)
			skippedCount++
			continue
		}

		// 存储到数据库
		if err := storage.Store(fileID, string(description), imageData, imageType); err != nil {
			log.Printf("❌ 迁移 %s 失败: %v", fileID, err)
			errorCount++
			continue
		}

		log.Printf("✅ 成功迁移: %s (%s, %d bytes)", fileID, imageType, len(imageData))
		migratedCount++
	}

	log.Printf("")
	log.Printf("===================")
	log.Printf("迁移完成!")
	log.Printf("===================")
	log.Printf("成功: %d", migratedCount)
	log.Printf("跳过: %d", skippedCount)
	log.Printf("错误: %d", errorCount)
	log.Printf("")

	if migratedCount > 0 {
		log.Printf("✅ 所有文件已成功迁移到数据库")
		log.Printf("")
		log.Printf("现在可以安全删除 in/ 和 out/ 目录:")
		log.Printf("  rm -rf ./in ./out")
		log.Printf("")
	}
}
