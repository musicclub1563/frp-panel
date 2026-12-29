package auth

import (
	"net/http"

	"github.com/VaalaCat/frp-panel/services/app"
	"github.com/VaalaCat/frp-panel/services/dao"
	"github.com/gin-gonic/gin"
)

// AdminListUsersHandler 列出全部用户，路由层已用 AuthAdmin 鉴权。
// 只返回管理界面需要的字段，不含密码哈希与 token。
func AdminListUsersHandler(appInstance app.Application) gin.HandlerFunc {
	return func(c *gin.Context) {
		users, err := dao.NewQuery(app.NewContext(c, appInstance)).AdminGetAllUsers()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		type userItem struct {
			UserID    int    `json:"userId"`
			Username  string `json:"username"`
			Email     string `json:"email"`
			Role      string `json:"role"`
			Status    int    `json:"status"`
			CreatedAt string `json:"createdAt"`
		}
		items := make([]userItem, 0, len(users))
		for _, u := range users {
			items = append(items, userItem{
				UserID:    u.UserID,
				Username:  u.UserName,
				Email:     u.Email,
				Role:      u.Role,
				Status:    u.Status,
				CreatedAt: u.CreatedAt.Format("2006-01-02 15:04:05"),
			})
		}
		c.JSON(http.StatusOK, gin.H{"users": items})
	}
}
