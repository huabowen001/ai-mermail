package internal

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3" // SQLite driver
	"golang.org/x/crypto/bcrypt"
)

// User 用户模型
type User struct {
	ID        int64
	Username  string
	Email     string
	Password  string // 加密后的密码
	CreatedAt time.Time
}

// UserDB 用户数据库管理
type UserDB struct {
	db *sql.DB
}

// NewUserDB 创建用户数据库实例
func NewUserDB(dbPath string) (*UserDB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	// 创建用户表
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		email TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_username ON users(username);
	CREATE INDEX IF NOT EXISTS idx_email ON users(email);
	`

	if _, err := db.Exec(createTableSQL); err != nil {
		return nil, fmt.Errorf("创建表失败: %w", err)
	}

	return &UserDB{db: db}, nil
}

// Close 关闭数据库连接
func (udb *UserDB) Close() error {
	return udb.db.Close()
}

// GetDB 获取数据库连接（用于其他模块）
func (udb *UserDB) GetDB() *sql.DB {
	return udb.db
}

// CreateUser 创建新用户
func (udb *UserDB) CreateUser(username, email, password string) (*User, error) {
	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	// 插入用户
	result, err := udb.db.Exec(
		"INSERT INTO users (username, email, password) VALUES (?, ?, ?)",
		username, email, string(hashedPassword),
	)
	if err != nil {
		return nil, fmt.Errorf("创建用户失败: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("获取用户ID失败: %w", err)
	}

	return &User{
		ID:        id,
		Username:  username,
		Email:     email,
		CreatedAt: time.Now(),
	}, nil
}

// GetUserByUsername 根据用户名获取用户
func (udb *UserDB) GetUserByUsername(username string) (*User, error) {
	user := &User{}
	err := udb.db.QueryRow(
		"SELECT id, username, email, password, created_at FROM users WHERE username = ?",
		username,
	).Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("用户不存在")
	}
	if err != nil {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	return user, nil
}

// GetUserByEmail 根据邮箱获取用户
func (udb *UserDB) GetUserByEmail(email string) (*User, error) {
	user := &User{}
	err := udb.db.QueryRow(
		"SELECT id, username, email, password, created_at FROM users WHERE email = ?",
		email,
	).Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("用户不存在")
	}
	if err != nil {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	return user, nil
}

// VerifyPassword 验证密码
func (udb *UserDB) VerifyPassword(user *User, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	return err == nil
}

// GetUserByID 根据ID获取用户
func (udb *UserDB) GetUserByID(id int64) (*User, error) {
	user := &User{}
	err := udb.db.QueryRow(
		"SELECT id, username, email, password, created_at FROM users WHERE id = ?",
		id,
	).Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("用户不存在")
	}
	if err != nil {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	return user, nil
}
