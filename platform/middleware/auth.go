package middleware

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// IsAuthenticated ensures the request has a user profile in session.
func IsAuthenticated(ctx *gin.Context) {
	session := sessions.Default(ctx)
	if session.Get("profile") == nil {
		ctx.Redirect(http.StatusTemporaryRedirect, "/")
		ctx.Abort()
		return
	}

	ctx.Next()
}
