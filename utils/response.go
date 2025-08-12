package utils

import "github.com/gin-gonic/gin"

func RespondWithError(ctx *gin.Context, code int, message string) {
	ctx.JSON(code, gin.H{
		"success": false,
		"error":   message,
	})
}

func RespondWithSuccess(ctx *gin.Context, data gin.H) {
	data["success"] = true
	ctx.JSON(200, data)
}
