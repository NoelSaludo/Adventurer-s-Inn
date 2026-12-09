package gateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type bearerTokenContextKey struct{}

const authenticatedUserIDKey = "auth.user_id"
const authenticatedManagerIDKey = "auth.manager_id"

func bearerTokenFromContext(ctx context.Context) string {
	token, _ := ctx.Value(bearerTokenContextKey{}).(string)
	return token
}

func AuthenticatedUserID(c *gin.Context) (string, bool) {
	userID, ok := c.Get(authenticatedUserIDKey)
	if !ok {
		return "", false
	}
	value, ok := userID.(string)
	return value, ok
}

func AuthenticatedManagerID(c *gin.Context) (string, bool) {
	managerID, ok := c.Get(authenticatedManagerIDKey)
	if !ok {
		return "", false
	}
	value, ok := managerID.(string)
	return value, ok
}

func SupabaseAuthMiddleware(supabaseURL, apiKey string) gin.HandlerFunc {
	client := &http.Client{Timeout: 5 * time.Second}
	userEndpoint := strings.TrimRight(supabaseURL, "/") + "/auth/v1/user"

	return func(c *gin.Context) {
		authorization := strings.Fields(c.GetHeader("Authorization"))
		if len(authorization) != 2 || !strings.EqualFold(authorization[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "bearer token required"})
			return
		}
		token := authorization[1]
		request, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, userEndpoint, nil)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "authentication service unavailable"})
			return
		}
		request.Header.Set("Authorization", "Bearer "+token)
		request.Header.Set("apikey", apiKey)

		response, err := client.Do(request)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "authentication service unavailable"})
			return
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			status := http.StatusUnauthorized
			if response.StatusCode >= http.StatusInternalServerError || response.StatusCode == http.StatusTooManyRequests {
				status = http.StatusServiceUnavailable
			}
			c.AbortWithStatusJSON(status, gin.H{"error": "invalid bearer token"})
			return
		}

		var user struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		}
		if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&user); err != nil || !uuidPattern.MatchString(user.ID) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid bearer token"})
			return
		}

		ctx := context.WithValue(c.Request.Context(), bearerTokenContextKey{}, token)
		c.Request = c.Request.WithContext(ctx)
		c.Set(authenticatedUserIDKey, user.ID)
		if managerID, ok := managerIDFromEmail(user.Email); ok {
			c.Set(authenticatedManagerIDKey, managerID)
		}
		c.Next()
	}
}

func managerIDFromEmail(email string) (string, bool) {
	parts := strings.Split(strings.TrimSpace(email), "@")
	if len(parts) != 2 || !strings.EqualFold(parts[1], "manager.adventurers-inn.internal") ||
		!uuidPattern.MatchString(parts[0]) {
		return "", false
	}
	return strings.ToLower(parts[0]), true
}
