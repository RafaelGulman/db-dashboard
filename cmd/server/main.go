package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	_ "modernc.org/sqlite"
)

var currentDB *sql.DB

func main() {
	r := gin.Default()

	// Статика
	r.Static("/static", "./static")
	// 👇 ДОБАВЬТЕ ЭТОТ РОУТ:
	r.GET("/", func(c *gin.Context) {
		c.File("./static/index.html")
	})

	// API: Подключение к БД (загрузка файла)
	r.POST("/api/connect", func(c *gin.Context) {
		file, err := c.FormFile("dbfile")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// Сохраняем файл во временную папку
		dst := filepath.Join("./uploads", file.Filename)
		if err := c.SaveUploadedFile(file, dst); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Открываем соединение
		db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", dst))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		currentDB = db
		c.JSON(http.StatusOK, gin.H{"message": "Connected", "file": file.Filename})
	})

	// API: Получение таблиц
	r.GET("/api/tables", func(c *gin.Context) {
		if currentDB == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "DB not connected"})
			return
		}
		rows, err := currentDB.Query("SELECT name FROM sqlite_master WHERE type='table';")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()
		var tables []string
		for rows.Next() {
			var name string
			rows.Scan(&name)
			tables = append(tables, name)
		}
		c.JSON(http.StatusOK, gin.H{"tables": tables})
	})

	// API: Выполнение запроса (с маскированием)
	r.POST("/api/query", func(c *gin.Context) {
		var req struct {
			Query string   `json:"query"`
			Mask  []string `json:"mask_columns"` // Колонки для маскирования
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// ВАЖНО: В продакшене нужно ограничивать только SELECT запросами!
		rows, err := currentDB.Query(req.Query)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		cols, _ := rows.Columns()
		results := make([]map[string]interface{}, 0)

		for rows.Next() {
			values := make([]interface{}, len(cols))
			scanArgs := make([]interface{}, len(cols))
			for i := range values {
				scanArgs[i] = &values[i]
			}
			rows.Scan(scanArgs...)

			rowMap := make(map[string]interface{})
			for i, col := range cols {
				val := values[i]
				// Логика маскирования
				for _, maskCol := range req.Mask {
					if col == maskCol {
						val = maskValue(val)
					}
				}
				rowMap[col] = val
			}
			results = append(results, rowMap)
		}
		c.JSON(http.StatusOK, results)
	})

	r.Run(":8080")
}

func maskValue(v interface{}) interface{} {
	if s, ok := v.(string); ok {
		if len(s) > 3 {
			return s[:2] + "***"
		}
		return "***"
	}
	return v
}
