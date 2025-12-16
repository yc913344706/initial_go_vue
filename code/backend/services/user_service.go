package services

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"vibe-backend/internal/database"
	"vibe-backend/models"

	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// UserService 用户服务
type UserService struct{}

// GetUserByID 根据ID获取用户
func (s *UserService) GetUserByID(id int) (*models.User, error) {
	query := `
		SELECT id, uuid, username, nickname, phone, email, is_active, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var user models.User
	err := database.DB.QueryRow(query, id).Scan(
		&user.ID,
		&user.UUID,
		&user.Username,
		&user.Nickname,
		&user.Phone,
		&user.Email,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

// GetUserByUUID 根据UUID获取用户
func (s *UserService) GetUserByUUID(uuid string) (*models.User, error) {
	query := `
		SELECT id, uuid, username, nickname, phone, email, is_active, created_at, updated_at
		FROM users
		WHERE uuid = $1
	`

	var user models.User
	err := database.DB.QueryRow(query, uuid).Scan(
		&user.ID,
		&user.UUID,
		&user.Username,
		&user.Nickname,
		&user.Phone,
		&user.Email,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

// GetUserByUsername 根据用户名获取用户
func (s *UserService) GetUserByUsername(username string) (*models.User, error) {
	query := `
		SELECT id, uuid, username, nickname, phone, email, password, is_active, created_at, updated_at
		FROM users
		WHERE username = $1
	`

	var user models.User
	err := database.DB.QueryRow(query, username).Scan(
		&user.ID,
		&user.UUID,
		&user.Username,
		&user.Nickname,
		&user.Phone,
		&user.Email,
		&user.Password,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

// GetAllUsers 获取所有用户
func (s *UserService) GetAllUsers(page, pageSize int, search string) ([]models.User, int, error) {
	// 计算总数
	countQuery := `SELECT COUNT(*) FROM users`
	var totalCount int
	err := database.DB.QueryRow(countQuery).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	// 构建查询条件
	query := `
		SELECT id, uuid, username, nickname, phone, email, is_active, created_at, updated_at
		FROM users
	`
	var params []interface{}

	if search != "" {
		query += " WHERE username ILIKE $" + fmt.Sprintf("%d", len(params)+1) + " OR email ILIKE $" + fmt.Sprintf("%d", len(params)+1)
		params = append(params, "%"+search+"%")
	}

	query += " ORDER BY id DESC"

	// 添加分页参数
	offset := (page - 1) * pageSize
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(params)+1, len(params)+2)
	params = append(params, pageSize, offset)

	rows, err := database.DB.Query(query, params...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID,
			&user.UUID,
			&user.Username,
			&user.Nickname,
			&user.Phone,
			&user.Email,
			&user.IsActive,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}

	return users, totalCount, nil
}

// CreateUser 创建新用户
func (s *UserService) CreateUser(req models.UserRegisterRequest) (*models.User, error) {
	// 检查用户名是否已存在
	existingUser, err := s.GetUserByUsername(req.Username)
	if err == nil && existingUser != nil {
		return nil, errors.New("username already exists")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	query := `
		INSERT INTO users (username, nickname, phone, email, password, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		RETURNING id, uuid, username, nickname, phone, email, is_active, created_at, updated_at
	`

	var user models.User
	err = database.DB.QueryRow(
		query,
		req.Username,
		req.Nickname,
		req.Phone,
		req.Email,
		string(hashedPassword),
		req.IsActive,
	).Scan(
		&user.ID,
		&user.UUID,
		&user.Username,
		&user.Nickname,
		&user.Phone,
		&user.Email,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" { // unique_violation
				return nil, errors.New("username or email already exists")
			}
		}
		return nil, err
	}

	return &user, nil
}

// UpdateUser 更新用户
func (s *UserService) UpdateUser(id int, req models.UserUpdateRequest) (*models.User, error) {
	// 检查用户是否存在
	_, err := s.GetUserByID(id)
	if err != nil {
		return nil, err
	}

	// 构建动态更新查询
	setParts := []string{}
	params := []interface{}{}
	paramIndex := 1

	if req.Username != nil {
		setParts = append(setParts, fmt.Sprintf("username = $%d", paramIndex))
		params = append(params, *req.Username)
		paramIndex++
	}
	if req.Nickname != nil {
		setParts = append(setParts, fmt.Sprintf("nickname = $%d", paramIndex))
		params = append(params, *req.Nickname)
		paramIndex++
	}
	if req.Phone != nil {
		setParts = append(setParts, fmt.Sprintf("phone = $%d", paramIndex))
		params = append(params, *req.Phone)
		paramIndex++
	}
	if req.Email != nil {
		setParts = append(setParts, fmt.Sprintf("email = $%d", paramIndex))
		params = append(params, *req.Email)
		paramIndex++
	}
	if req.Password != nil {
		// 加密新密码
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, errors.New("failed to hash password")
		}
		setParts = append(setParts, fmt.Sprintf("password = $%d", paramIndex))
		params = append(params, string(hashedPassword))
		paramIndex++
	}
	if req.IsActive != nil {
		setParts = append(setParts, fmt.Sprintf("is_active = $%d", paramIndex))
		params = append(params, *req.IsActive)
		paramIndex++
	}

	if len(setParts) == 0 {
		return nil, errors.New("no fields to update")
	}

	// 添加更新时间和 ID 参数
	setParts = append(setParts, fmt.Sprintf("updated_at = $%d", paramIndex))
	params = append(params, time.Now())
	paramIndex++
	params = append(params, id)

	query := fmt.Sprintf("UPDATE users SET %s WHERE id = $%d RETURNING id, uuid, username, nickname, phone, email, is_active, created_at, updated_at",
		strings.Join(setParts, ", "), paramIndex)

	var user models.User
	err = database.DB.QueryRow(query, params...).Scan(
		&user.ID,
		&user.UUID,
		&user.Username,
		&user.Nickname,
		&user.Phone,
		&user.Email,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(id int) error {
	query := `
		DELETE FROM users
		WHERE id = $1
	`

	result, err := database.DB.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("user not found")
	}

	log.Printf("User %d deleted", id)
	return nil
}

// AuthenticateUser 验证用户登录
func (s *UserService) AuthenticateUser(req models.UserLoginRequest) (*models.User, error) {
	user, err := s.GetUserByUsername(req.Username)
	if err != nil {
		log.Printf("Authentication failed: user %s not found, error: %v", req.Username, err)
		return nil, errors.New("invalid credentials")
	}

	// 验证密码
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		log.Printf("Authentication failed: invalid password for user %s", req.Username)
		return nil, errors.New("invalid credentials")
	}

	log.Printf("Authentication successful: user %s authenticated", req.Username)
	return user, nil
}