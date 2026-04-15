package auth

import (
	"GoFoundryX/backend/database"
	"time"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

const (
	ErrDBNotConnected          = 10001
	ErrInvalidRequest          = 20001
	ErrMissingFields           = 20002
	ErrCountUsers              = 40001
	ErrHashPassword            = 40002
	ErrInsertUser              = 40003
	ErrUpdateUser              = 40004
	ErrDeleteUser              = 40005
	ErrListUsers               = 40006
	ErrScanUsers               = 40007
	ErrInvalidID               = 20003
	ErrInvalidCredentials      = 30001
	ErrAccountIsInactive       = 30002
	EmailAndPasswordDoNotMatch = 70001
	FirstAccess                = 60003
)

func CreateUserHandler(c *fiber.Ctx) error {

	var data UserModel

	if err := c.BodyParser(&data); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"code":    ErrInvalidRequest,
			"error":   "request invalido",
		})
	}

	if data.Username == "" || data.Email == "" || data.PasswordHash == "" {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"code":    ErrMissingFields,
			"error":   "username, email e senha sao obrigatorios",
		})
	}

	var count int
	err := database.DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"code":    ErrCountUsers,
			"error":   "erro ao verificar usuarios",
		})
	}

	if count == 0 {
		data.Role = "Manager"
	} else {
		data.Role = "Collaborator"
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(data.PasswordHash), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"code":    ErrHashPassword,
			"error":   "erro ao gerar hash",
		})
	}

	data.PasswordHash = string(hash)

	if data.CreatedAt.IsZero() {
		data.CreatedAt = time.Now()
	}

	data.IsActive = true

	_, err = database.DB.Exec(
		`INSERT INTO users (username, email, password_hash, role, is_active, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		data.Username,
		data.Email,
		data.PasswordHash,
		data.Role,
		data.IsActive,
		data.CreatedAt,
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"code":    ErrInsertUser,
			"error":   "erro ao inserir usuario",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"code":    0,
		"message": "usuario criado com sucesso",
	})
}

func LoginHandler(c *fiber.Ctx) error {

	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"code":    ErrInvalidRequest,
			"error":   "request invalido",
		})
	}

	if input.Email == "" || input.Password == "" {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"code":    EmailAndPasswordDoNotMatch,
			"error":   "email e senha sao obrigatorios",
		})
	}

	var user UserModel

	err := database.DB.QueryRow(
		`SELECT id, username, email, password_hash, role, is_active 
		 FROM users WHERE email = ?`,
		input.Email,
	).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.IsActive,
	)

	if err != nil {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"code":    ErrInvalidCredentials,
			"error":   "credenciais invalidas",
		})
	}

	if !user.IsActive {
		return c.Status(403).JSON(fiber.Map{
			"success": false,
			"code":    ErrAccountIsInactive,
			"error":   "usuario inativo",
		})
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password))
	if err != nil {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"code":    ErrInvalidCredentials,
			"error":   "credenciais invalidas",
		})
	}

	now := time.Now()
	_, _ = database.DB.Exec(
		"UPDATE users SET last_login = ? WHERE id = ?",
		now,
		user.ID,
	)

	return c.JSON(fiber.Map{
		"success": true,
		"code":    0,
		"message": "login realizado com sucesso",
		"data": fiber.Map{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
			"role":     user.Role,
		},
	})
}

func UpdateUserHandler(c *fiber.Ctx) error {

	var data UserModel

	if err := c.BodyParser(&data); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"code":    ErrInvalidRequest,
			"error":   "request invalido",
		})
	}

	_, err := database.DB.Exec(
		`UPDATE users 
		 SET username = ?, email = ?, role = ?, is_active = ?, updated_at = ? 
		 WHERE id = ?`,
		data.Username,
		data.Email,
		data.Role,
		data.IsActive,
		time.Now(),
		data.ID,
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"code":    ErrUpdateUser,
			"error":   "erro ao atualizar usuario",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"code":    0,
		"message": "usuario atualizado com sucesso",
	})
}

func DeleteUserHandler(c *fiber.Ctx) error {

	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"code":    ErrInvalidID,
			"error":   "id invalido",
		})
	}

	_, err = database.DB.Exec("DELETE FROM users WHERE id = ?", id)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"code":    ErrDeleteUser,
			"error":   "erro ao remover usuario",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"code":    0,
		"message": "usuario removido com sucesso",
	})
}

func ListUsersHandler(c *fiber.Ctx) error {

	rows, err := database.DB.Query(
		`SELECT id, username, email, role, is_active, created_at, updated_at FROM users`,
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"code":    ErrListUsers,
			"error":   "erro ao buscar usuarios",
		})
	}
	defer rows.Close()

	var items []UserModel

	for rows.Next() {
		var item UserModel

		if err := rows.Scan(
			&item.ID,
			&item.Username,
			&item.Email,
			&item.Role,
			&item.IsActive,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return c.Status(500).JSON(fiber.Map{
				"success": false,
				"code":    ErrScanUsers,
				"error":   "erro ao ler usuarios",
			})
		}

		items = append(items, item)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"code":    0,
		"data":    items,
	})
}
