package middleware

import "github.com/gin-gonic/gin"

func GetUserID(c *gin.Context) uint {
    userID, exists := c.Get("userID")

    if !exists {
        return 0
    }

    id, ok := userID.(uint)

    if !ok {
        return 0
    }

    return id
}