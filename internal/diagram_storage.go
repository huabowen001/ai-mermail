package internal

import (
	"database/sql"
	"fmt"
	"time"
)

// DiagramStorage 图表存储数据库管理
type DiagramStorage struct {
	db *sql.DB
}

// DiagramData 图表数据模型
type DiagramData struct {
	ID          string
	Description string
	ImageData   []byte
	ImageType   string
	LastTouched time.Time
	CreatedAt   time.Time
}

// NewDiagramStorage 创建图表存储实例
func NewDiagramStorage(db *sql.DB) (*DiagramStorage, error) {
	// 创建图表存储表
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS diagram_storage (
		id TEXT PRIMARY KEY,
		description TEXT NOT NULL,
		image_data BLOB NOT NULL,
		image_type TEXT NOT NULL,
		last_touched DATETIME NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_diagram_last_touched ON diagram_storage(last_touched);
	`

	if _, err := db.Exec(createTableSQL); err != nil {
		return nil, fmt.Errorf("创建图表存储表失败: %w", err)
	}

	return &DiagramStorage{db: db}, nil
}

// Store 存储图表数据
func (ds *DiagramStorage) Store(id, description string, imageData []byte, imageType string) error {
	_, err := ds.db.Exec(
		`INSERT OR REPLACE INTO diagram_storage (id, description, image_data, image_type, last_touched) 
		VALUES (?, ?, ?, ?, ?)`,
		id, description, imageData, imageType, time.Now(),
	)
	if err != nil {
		return fmt.Errorf("存储图表失败: %w", err)
	}
	return nil
}

// Get 获取图表数据
func (ds *DiagramStorage) Get(id string) (*DiagramData, error) {
	var data DiagramData
	err := ds.db.QueryRow(
		`SELECT id, description, image_data, image_type, last_touched, created_at 
		FROM diagram_storage WHERE id = ?`,
		id,
	).Scan(&data.ID, &data.Description, &data.ImageData, &data.ImageType, &data.LastTouched, &data.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("获取图表失败: %w", err)
	}

	return &data, nil
}

// Exists 检查图表是否存在
func (ds *DiagramStorage) Exists(id string) (bool, error) {
	var exists bool
	err := ds.db.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM diagram_storage WHERE id = ?)`,
		id,
	).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("检查图表存在失败: %w", err)
	}
	return exists, nil
}

// Touch 更新图表的最后访问时间
func (ds *DiagramStorage) Touch(id string) error {
	_, err := ds.db.Exec(
		`UPDATE diagram_storage SET last_touched = ? WHERE id = ?`,
		time.Now(), id,
	)
	if err != nil {
		return fmt.Errorf("更新访问时间失败: %w", err)
	}
	return nil
}

// GetAll 获取所有图表ID和最后访问时间
func (ds *DiagramStorage) GetAll() ([]DiagramData, error) {
	rows, err := ds.db.Query(
		`SELECT id, description, image_type, last_touched, created_at 
		FROM diagram_storage ORDER BY last_touched DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("获取所有图表失败: %w", err)
	}
	defer rows.Close()

	var diagrams []DiagramData
	for rows.Next() {
		var d DiagramData
		err := rows.Scan(&d.ID, &d.Description, &d.ImageType, &d.LastTouched, &d.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("扫描图表数据失败: %w", err)
		}
		diagrams = append(diagrams, d)
	}

	return diagrams, nil
}

// Delete 删除图表
func (ds *DiagramStorage) Delete(id string) error {
	_, err := ds.db.Exec(`DELETE FROM diagram_storage WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("删除图表失败: %w", err)
	}
	return nil
}

// DeleteOlderThan 删除超过指定时间未访问的图表
func (ds *DiagramStorage) DeleteOlderThan(duration time.Duration) (int, error) {
	cutoffTime := time.Now().Add(-duration)
	result, err := ds.db.Exec(
		`DELETE FROM diagram_storage WHERE last_touched < ?`,
		cutoffTime,
	)
	if err != nil {
		return 0, fmt.Errorf("删除旧图表失败: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("获取删除行数失败: %w", err)
	}

	return int(rowsAffected), nil
}

// GetCount 获取图表总数
func (ds *DiagramStorage) GetCount() (int, error) {
	var count int
	err := ds.db.QueryRow(`SELECT COUNT(*) FROM diagram_storage`).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("获取图表数量失败: %w", err)
	}
	return count, nil
}
