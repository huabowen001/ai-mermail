package internal

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// HistoryRecord 历史记录主表模型（记录基本信息）
type HistoryRecord struct {
	ID          int64
	UserID      int64
	Name        string // 图表名称
	Description string // 描述
	DiagramType string // 图表类型
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// HistoryVersion 历史版本模型（存储每个版本的详细内容）
type HistoryVersion struct {
	ID          int64
	HistoryID   int64  // 关联history表的主键
	VersionNum  int    // 版本号（从1开始）
	Name        string // 版本名称
	Description string // 版本描述
	MermaidCode string // Mermaid代码
	DiagramID   string // 图表ID（关联diagram_storage表）
	CreatedAt   time.Time
}

// History 组合结构（用于API响应，包含最新版本信息）
type History struct {
	ID          int64
	UserID      int64
	Description string
	MermaidCode string
	DiagramType string
	DiagramID   string // 图表ID（关联diagram_storage表）
	HistoryID   int64  // 主记录ID
	VersionNum  int    // 版本号
	CreatedAt   time.Time
}

// HistoryDB 历史记录数据库管理
type HistoryDB struct {
	db *sql.DB
}

// NewHistoryDB 创建历史记录数据库实例（使用已存在的数据库连接）
func NewHistoryDB(db *sql.DB) (*HistoryDB, error) {
	// 创建历史记录主表
	createHistoryTableSQL := `
	CREATE TABLE IF NOT EXISTS history (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		name TEXT,
		description TEXT,
		diagram_type TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_history_user_id ON history(user_id);
	CREATE INDEX IF NOT EXISTS idx_history_created_at ON history(created_at);
	`

	if _, err := db.Exec(createHistoryTableSQL); err != nil {
		return nil, fmt.Errorf("创建历史记录表失败: %w", err)
	}

	// 创建版本表
	createVersionsTableSQL := `
	CREATE TABLE IF NOT EXISTS history_versions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		history_id INTEGER NOT NULL,
		version_num INTEGER NOT NULL,
		name TEXT,
		description TEXT,
		mermaid_code TEXT NOT NULL,
		diagram_id TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (history_id) REFERENCES history(id) ON DELETE CASCADE,
		UNIQUE(history_id, version_num)
	);
	CREATE INDEX IF NOT EXISTS idx_versions_history_id ON history_versions(history_id);
	CREATE INDEX IF NOT EXISTS idx_versions_version_num ON history_versions(version_num);
	CREATE INDEX IF NOT EXISTS idx_versions_created_at ON history_versions(created_at);
	`

	if _, err := db.Exec(createVersionsTableSQL); err != nil {
		return nil, fmt.Errorf("创建版本表失败: %w", err)
	}

	// 迁移旧数据（如果存在）- 必须先执行，确保列存在
	migrateOldData(db)

	// 创建可能不存在的索引（在迁移之后）
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_versions_diagram_id ON history_versions(diagram_id)`)

	return &HistoryDB{db: db}, nil
}

// migrateOldData 迁移旧版本的数据结构
func migrateOldData(db *sql.DB) {
	// 总是检查并添加缺失的列（无论是否有旧结构）
	// 1. 创建name列（如果不存在）
	migrateColumn(db, "history", "name", "TEXT")
	// 2. 创建updated_at列（如果不存在）
	migrateColumn(db, "history", "updated_at", "DATETIME DEFAULT CURRENT_TIMESTAMP")
	// 3. 为版本表添加name和description列（如果不存在）
	migrateColumn(db, "history_versions", "name", "TEXT")
	migrateColumn(db, "history_versions", "description", "TEXT")
	// 4. 为版本表添加diagram_id列（如果不存在）
	migrateColumn(db, "history_versions", "diagram_id", "TEXT")

	// 检查是否有旧的mermaid_code列
	rows, err := db.Query("PRAGMA table_info(history)")
	if err != nil {
		return
	}
	defer rows.Close()

	hasOldStructure := false
	for rows.Next() {
		var cid int
		var name string
		var dataType string
		var notNull int
		var defaultValue interface{}
		var pk int

		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &pk); err != nil {
			continue
		}

		if name == "mermaid_code" {
			hasOldStructure = true
			break
		}
	}

	if hasOldStructure {
		// 迁移旧数据到新结构

		// 3. 将旧数据迁移到新表结构
		_, _ = db.Exec(`
			INSERT INTO history_versions (history_id, version_num, mermaid_code, created_at)
			SELECT id, 
				COALESCE(version_num, 1),
				mermaid_code,
				created_at
			FROM history
			WHERE mermaid_code IS NOT NULL
			AND NOT EXISTS (
				SELECT 1 FROM history_versions WHERE history_versions.history_id = history.id
			)
		`)

		// 4. 更新name字段（从description中提取）
		_, _ = db.Exec(`
			UPDATE history 
			SET name = CASE 
				WHEN description LIKE '% - %' THEN 
					SUBSTR(description, 1, INSTR(description, ' - ') - 1)
				ELSE description
			END
			WHERE name IS NULL OR name = ''
		`)
	}
}

// migrateColumn 检查列是否存在，如果不存在则添加
func migrateColumn(db *sql.DB, tableName, columnName, columnDef string) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", tableName))
	if err != nil {
		return
	}
	defer rows.Close()

	var found bool
	for rows.Next() {
		var cid int
		var name string
		var dataType string
		var notNull int
		var defaultValue interface{}
		var pk int

		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &pk); err != nil {
			continue
		}

		if name == columnName {
			found = true
			break
		}
	}

	if !found {
		_, _ = db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", tableName, columnName, columnDef))
	}
}

// CreateHistory 创建新历史记录（总是创建新记录）或基于现有记录创建新版本
// 如果 existingHistoryID 为 nil，创建新记录；否则为指定记录创建新版本
func (hdb *HistoryDB) CreateHistory(userID int64, description, mermaidCode, diagramType, diagramID string, existingHistoryID *int64) (*History, error) {
	tx, err := hdb.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	// 提取图表名称和描述
	name := description
	desc := ""
	if idx := strings.Index(description, " - "); idx >= 0 {
		name = description[:idx]
		desc = description[idx+3:]
	}
	if name == "" {
		name = description
	}

	var historyID int64

	if existingHistoryID != nil && *existingHistoryID > 0 {
		// 场景：基于现有记录创建新版本
		// 验证该记录是否属于当前用户
		var exists bool
		err = tx.QueryRow(
			`SELECT EXISTS(SELECT 1 FROM history WHERE id = ? AND user_id = ?)`,
			*existingHistoryID, userID,
		).Scan(&exists)

		if err != nil || !exists {
			return nil, fmt.Errorf("历史记录不存在或无权限")
		}

		historyID = *existingHistoryID

		// 更新记录的updated_at和diagram_type（但不更新name和description，它们属于版本）
		_, err = tx.Exec(
			`UPDATE history SET updated_at = CURRENT_TIMESTAMP, diagram_type = ? WHERE id = ?`,
			diagramType, historyID,
		)
		if err != nil {
			return nil, fmt.Errorf("更新历史记录失败: %w", err)
		}
	} else {
		// 场景：创建全新的历史记录
		result, err := tx.Exec(
			`INSERT INTO history (user_id, name, description, diagram_type) VALUES (?, ?, ?, ?)`,
			userID, name, desc, diagramType,
		)
		if err != nil {
			return nil, fmt.Errorf("创建历史记录失败: %w", err)
		}

		historyID, err = result.LastInsertId()
		if err != nil {
			return nil, fmt.Errorf("获取历史记录ID失败: %w", err)
		}
	}

	// 获取当前版本总数和最大版本号
	var versionCount int
	var maxVersion int
	err = tx.QueryRow(
		`SELECT COUNT(*), COALESCE(MAX(version_num), 0) FROM history_versions WHERE history_id = ?`,
		historyID,
	).Scan(&versionCount, &maxVersion)

	if err != nil {
		return nil, fmt.Errorf("获取版本信息失败: %w", err)
	}

	// 如果已经有20个或更多版本，删除最旧的版本（保持最多20个）
	// 在创建新版本之前删除，这样创建后正好是20个
	if versionCount >= 20 {
		// 删除 created_at 最早的版本（最旧的）
		_, err = tx.Exec(
			`DELETE FROM history_versions 
			WHERE history_id = ? 
			AND id = (
				SELECT id FROM history_versions 
				WHERE history_id = ? 
				ORDER BY created_at ASC 
				LIMIT 1
			)`,
			historyID, historyID,
		)
		if err != nil {
			return nil, fmt.Errorf("删除旧版本失败: %w", err)
		}
		// 重新获取最大版本号（可能变化了）
		err = tx.QueryRow(
			`SELECT COALESCE(MAX(version_num), 0) FROM history_versions WHERE history_id = ?`,
			historyID,
		).Scan(&maxVersion)
		if err != nil {
			return nil, fmt.Errorf("获取版本号失败: %w", err)
		}
	}

	newVersion := maxVersion + 1

	// 如果是创建新版本（已有版本）且名称/描述为空，则从最新版本继承
	if existingHistoryID != nil && maxVersion > 0 {
		if name == "" || desc == "" {
			var latestName, latestDesc string
			err = tx.QueryRow(
				`SELECT COALESCE(name, ''), COALESCE(description, '') 
				FROM history_versions 
				WHERE history_id = ? 
				ORDER BY version_num DESC 
				LIMIT 1`,
				historyID,
			).Scan(&latestName, &latestDesc)

			if err == nil {
				if name == "" {
					name = latestName
				}
				if desc == "" {
					desc = latestDesc
				}
			}
		}
	}

	// 创建新版本，包含名称、描述和图表ID
	_, err = tx.Exec(
		`INSERT INTO history_versions (history_id, version_num, name, description, mermaid_code, diagram_id) VALUES (?, ?, ?, ?, ?, ?)`,
		historyID, newVersion, name, desc, mermaidCode, diagramID,
	)
	if err != nil {
		return nil, fmt.Errorf("创建版本失败: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("提交事务失败: %w", err)
	}

	// 获取创建时间
	var createdAt time.Time
	hdb.db.QueryRow(
		`SELECT created_at FROM history WHERE id = ?`,
		historyID,
	).Scan(&createdAt)

	return &History{
		ID:          historyID,
		UserID:      userID,
		Description: description,
		MermaidCode: mermaidCode,
		DiagramType: diagramType,
		HistoryID:   historyID,
		VersionNum:  newVersion,
		CreatedAt:   createdAt,
	}, nil
}

// GetHistoryByUserID 获取用户的历史记录（返回最新版本）
func (hdb *HistoryDB) GetHistoryByUserID(userID int64, limit int) ([]*History, error) {
	if limit <= 0 {
		limit = 50
	}

	rows, err := hdb.db.Query(
		`SELECT h.id, h.user_id, 
			COALESCE(h.name || CASE WHEN h.description != '' THEN ' - ' || h.description ELSE '' END, '') as description,
			h.diagram_type, h.created_at,
			hv.version_num, hv.mermaid_code, COALESCE(hv.diagram_id, '')
		FROM history h
		LEFT JOIN history_versions hv ON h.id = hv.history_id
		WHERE h.user_id = ?
		AND hv.version_num = (
			SELECT MAX(version_num) FROM history_versions WHERE history_id = h.id
		)
		ORDER BY h.updated_at DESC, h.created_at DESC
		LIMIT ?`,
		userID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("查询历史记录失败: %w", err)
	}
	defer rows.Close()

	var histories []*History
	for rows.Next() {
		h := &History{}
		var description sql.NullString
		var diagramType sql.NullString

		err := rows.Scan(&h.ID, &h.UserID, &description, &diagramType, &h.CreatedAt, &h.VersionNum, &h.MermaidCode, &h.DiagramID)
		if err != nil {
			return nil, fmt.Errorf("扫描历史记录失败: %w", err)
		}

		if description.Valid {
			h.Description = description.String
		}
		if diagramType.Valid {
			h.DiagramType = diagramType.String
		}
		h.HistoryID = h.ID

		histories = append(histories, h)
	}

	return histories, nil
}

// GetHistoryByID 根据ID获取历史记录（最新版本）
func (hdb *HistoryDB) GetHistoryByID(id, userID int64) (*History, error) {
	h := &History{}
	var description sql.NullString
	var diagramType sql.NullString

	err := hdb.db.QueryRow(
		`SELECT h.id, h.user_id,
			COALESCE(h.name || CASE WHEN h.description != '' THEN ' - ' || h.description ELSE '' END, '') as description,
			h.diagram_type, h.created_at,
			hv.version_num, hv.mermaid_code
		FROM history h
		LEFT JOIN history_versions hv ON h.id = hv.history_id
		WHERE h.id = ? AND h.user_id = ?
		AND hv.version_num = (
			SELECT MAX(version_num) FROM history_versions WHERE history_id = h.id
		)`,
		id, userID,
	).Scan(&h.ID, &h.UserID, &description, &diagramType, &h.CreatedAt, &h.VersionNum, &h.MermaidCode)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("历史记录不存在")
	}
	if err != nil {
		return nil, fmt.Errorf("查询历史记录失败: %w", err)
	}

	if description.Valid {
		h.Description = description.String
	}
	if diagramType.Valid {
		h.DiagramType = diagramType.String
	}
	h.HistoryID = h.ID

	return h, nil
}

// GetVersionsByHistoryID 根据历史记录ID获取所有版本
func (hdb *HistoryDB) GetVersionsByHistoryID(historyID, userID int64) ([]*HistoryVersion, error) {
	// 验证记录属于该用户
	var exists bool
	err := hdb.db.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM history WHERE id = ? AND user_id = ?)`,
		historyID, userID,
	).Scan(&exists)

	if err != nil || !exists {
		return nil, fmt.Errorf("历史记录不存在或无权限")
	}

	rows, err := hdb.db.Query(
		`SELECT id, history_id, version_num, COALESCE(name, ''), COALESCE(description, ''), mermaid_code, COALESCE(diagram_id, ''), created_at
		FROM history_versions
		WHERE history_id = ?
		ORDER BY version_num DESC`,
		historyID,
	)
	if err != nil {
		return nil, fmt.Errorf("查询版本列表失败: %w", err)
	}
	defer rows.Close()

	var versions []*HistoryVersion
	for rows.Next() {
		v := &HistoryVersion{}
		err := rows.Scan(&v.ID, &v.HistoryID, &v.VersionNum, &v.Name, &v.Description, &v.MermaidCode, &v.DiagramID, &v.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("扫描版本记录失败: %w", err)
		}
		versions = append(versions, v)
	}

	return versions, nil
}

// RollbackToVersion 回滚到指定版本（创建新版本）
func (hdb *HistoryDB) RollbackToVersion(historyID, versionID, userID int64) (*History, error) {
	tx, err := hdb.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("开始事务失败: %w", err)
	}
	defer tx.Rollback()

	// 验证记录属于该用户
	var exists bool
	err = tx.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM history WHERE id = ? AND user_id = ?)`,
		historyID, userID,
	).Scan(&exists)

	if err != nil || !exists {
		return nil, fmt.Errorf("历史记录不存在或无权限")
	}

	// 获取要回滚的版本
	var version HistoryVersion
	err = tx.QueryRow(
		`SELECT id, history_id, version_num, COALESCE(name, ''), COALESCE(description, ''), mermaid_code, COALESCE(diagram_id, ''), created_at
		FROM history_versions
		WHERE id = ? AND history_id = ?`,
		versionID, historyID,
	).Scan(&version.ID, &version.HistoryID, &version.VersionNum, &version.Name, &version.Description, &version.MermaidCode, &version.DiagramID, &version.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("版本记录不存在")
	}
	if err != nil {
		return nil, fmt.Errorf("获取版本记录失败: %w", err)
	}

	// 获取当前版本总数和最大版本号
	var versionCount int
	var maxVersion int
	err = tx.QueryRow(
		`SELECT COUNT(*), COALESCE(MAX(version_num), 0) FROM history_versions WHERE history_id = ?`,
		historyID,
	).Scan(&versionCount, &maxVersion)

	if err != nil {
		return nil, fmt.Errorf("获取版本信息失败: %w", err)
	}

	// 如果已经有20个或更多版本，删除最旧的版本（保持最多20个）
	// 在创建新版本之前删除，这样创建后正好是20个
	if versionCount >= 20 {
		// 删除 created_at 最早的版本（最旧的）
		_, err = tx.Exec(
			`DELETE FROM history_versions 
			WHERE history_id = ? 
			AND id = (
				SELECT id FROM history_versions 
				WHERE history_id = ? 
				ORDER BY created_at ASC 
				LIMIT 1
			)`,
			historyID, historyID,
		)
		if err != nil {
			return nil, fmt.Errorf("删除旧版本失败: %w", err)
		}
		// 重新获取最大版本号（可能变化了）
		err = tx.QueryRow(
			`SELECT COALESCE(MAX(version_num), 0) FROM history_versions WHERE history_id = ?`,
			historyID,
		).Scan(&maxVersion)
		if err != nil {
			return nil, fmt.Errorf("获取版本号失败: %w", err)
		}
	}

	newVersion := maxVersion + 1

	// 创建新版本（基于回滚的版本，包含名称、描述和diagram_id）
	_, err = tx.Exec(
		`INSERT INTO history_versions (history_id, version_num, name, description, mermaid_code, diagram_id) VALUES (?, ?, ?, ?, ?, ?)`,
		historyID, newVersion, version.Name, version.Description, version.MermaidCode, version.DiagramID,
	)
	if err != nil {
		return nil, fmt.Errorf("创建回滚版本失败: %w", err)
	}

	// 更新记录的updated_at
	_, _ = tx.Exec(`UPDATE history SET updated_at = CURRENT_TIMESTAMP WHERE id = ?`, historyID)

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("提交事务失败: %w", err)
	}

	// 获取记录信息
	var record HistoryRecord
	var createdAt time.Time
	hdb.db.QueryRow(
		`SELECT id, user_id, name, description, diagram_type, created_at
		FROM history WHERE id = ?`,
		historyID,
	).Scan(&record.ID, &record.UserID, &record.Name, &record.Description, &record.DiagramType, &createdAt)

	description := record.Name
	if record.Description != "" {
		description = record.Name + " - " + record.Description
	}

	return &History{
		ID:          historyID,
		UserID:      userID,
		Description: description,
		MermaidCode: version.MermaidCode,
		DiagramType: record.DiagramType,
		HistoryID:   historyID,
		VersionNum:  newVersion,
		CreatedAt:   createdAt,
	}, nil
}

// DeleteHistory 删除历史记录（会级联删除所有版本）
func (hdb *HistoryDB) DeleteHistory(id, userID int64) error {
	result, err := hdb.db.Exec("DELETE FROM history WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return fmt.Errorf("删除历史记录失败: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("获取受影响行数失败: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("历史记录不存在或无权限删除")
	}

	return nil
}

// DeleteAllUserHistory 删除用户的所有历史记录
func (hdb *HistoryDB) DeleteAllUserHistory(userID int64) error {
	_, err := hdb.db.Exec("DELETE FROM history WHERE user_id = ?", userID)
	if err != nil {
		return fmt.Errorf("删除所有历史记录失败: %w", err)
	}
	return nil
}

// GetHistoryCount 获取用户的历史记录总数
func (hdb *HistoryDB) GetHistoryCount(userID int64) (int, error) {
	var count int
	err := hdb.db.QueryRow("SELECT COUNT(*) FROM history WHERE user_id = ?", userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("获取历史记录数量失败: %w", err)
	}
	return count, nil
}

// ExtractDiagramType 从Mermaid代码中提取图表类型
func ExtractDiagramType(mermaidCode string) string {
	code := mermaidCode
	if len(code) > 50 {
		code = code[:50]
	}

	// 简单的图表类型识别
	if containsAny(code, []string{"flowchart", "graph"}) {
		return "流程图"
	}
	if containsAny(code, []string{"sequenceDiagram"}) {
		return "序列图"
	}
	if containsAny(code, []string{"classDiagram"}) {
		return "类图"
	}
	if containsAny(code, []string{"stateDiagram"}) {
		return "状态图"
	}
	if containsAny(code, []string{"erDiagram"}) {
		return "ER图"
	}
	if containsAny(code, []string{"gantt"}) {
		return "甘特图"
	}
	if containsAny(code, []string{"pie"}) {
		return "饼图"
	}
	if containsAny(code, []string{"journey"}) {
		return "旅程图"
	}
	if containsAny(code, []string{"gitGraph"}) {
		return "Git图"
	}
	return "其他"
}

// containsAny 检查字符串是否包含任意一个子串
func containsAny(s string, substrs []string) bool {
	for _, substr := range substrs {
		if contains(s, substr) {
			return true
		}
	}
	return false
}

// contains 简单的字符串包含检查
func contains(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
