package handler

import (
	"fmt"
	"log"
	"net/http"
	"regexp"

	"github.com/dlr0w/go-samurai-store/backend/internal/database"
	"github.com/gin-gonic/gin"
)

type RecieveInquiries struct {
	Name    string `json:"name" binding:"required"`
	Email   string `json:"email" binding:"required"`
	Message string `json:"message" binding:"required"`
}

type ResponseInquiries struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Message   string `json:"message"`
	CreatedAt string `json:"created_at"`
}

func CreateInquiryHandler(c *gin.Context) {
	var req RecieveInquiries

	// HTTPリクエストボディに構造体をバインドする.
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("HTTPリクエストのボディのバインドエラー: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "不正なJSONです。"})
		return
	}

	//　必須項目のバリデーションチェック
	emailPattern := regexp.MustCompile(`^[a-zA-z0-9.]+@[a-zA-z0-9.]+$`)
	if !emailPattern.MatchString(req.Email) {
		log.Println("メールアドレスのバリデーションエラー")
		c.JSON(http.StatusBadRequest, gin.H{"error": "メールアドレスの形式が正しくありません"})
		return
	}

	if len(req.Name) == 0 || len(req.Message) == 0 {
		log.Println("必須項目の入力がありません。")
		c.JSON(http.StatusBadRequest, gin.H{"error": "入力内容がありません"})
		return
	}

	db := database.GetDB()

	// お問い合わせを新規登録するためのクエリ
	insertQuery := `INSERT INTO inquiries (name, email, message, created_at) VALUES (?, ?, ?, CURRENT_TIMESTAMP)`

	_, err := db.Exec(insertQuery, req.Name, req.Email, req.Message)
	if err != nil {
		log.Printf("DB接続エラー:%v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB接続エラー"})
		return
	}

	// 登録成功のレスポンスを返す
	c.JSON(http.StatusOK, gin.H{"message": "お問い合わせが完了しました"})
}

func ListInquiriesHandler(c *gin.Context) {
	fmt.Println("よばれたあああああ")
	// DB接続
	db := database.GetDB()

	query := `
		SELECT *
		FROM inquiries
		ORDER BY created_at DESC
	`
	rows, err := db.Query(query)

	defer rows.Close()

	// JSON構造体を作るためのリスト変数
	res := []ResponseInquiries{}

	for rows.Next() {
		// レスポンス用の構造体を定義
		var r ResponseInquiries
		if err := rows.Scan(
			&r.ID,
			&r.Name,
			&r.Email,
			&r.Message,
			&r.CreatedAt,
		); err != nil {
			fmt.Printf("お問い合わせ一覧のスキャンエラー:%v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
			return
		}
		res = append(res, r)
	}
	if err = rows.Err(); err != nil {
		log.Printf("お問い合わせ一覧データ取得中の行エラー: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}

	// 成功時にお問い合わせ一覧を返却する
	c.JSON(http.StatusOK, res)
}
