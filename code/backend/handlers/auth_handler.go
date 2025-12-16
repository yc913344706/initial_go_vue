package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"vibe-backend/models"
	"vibe-backend/services"
)

// LoginHandler handles the standard login endpoint
// This endpoint will initiate the OAuth2 login flow with Hydra
func StandardLoginHandler(c *gin.Context) {
	var req models.UserLoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Login error: failed to bind JSON: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	log.Printf("Login attempt for username: %s", req.Username)

	// Authenticate user credentials against our user database
	userService := &services.UserService{}
	user, err := userService.AuthenticateUser(req)
	if err != nil {
		log.Printf("Login failed for username: %s, error: %v", req.Username, err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	log.Printf("User %s authenticated successfully with UUID: %s", user.Username, user.UUID)

	// In a real OAuth2 flow, we would redirect to Hydra login endpoint
	// But since the frontend expects a direct response, we'll need to initiate
	// the OAuth2 flow programmatically or provide a custom solution

	// For demo purposes, return user info similar to what frontend expects
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg": "success",
		"data": map[string]interface{}{
			"access_token": fmt.Sprintf("fake_access_token_for_user_%s", user.UUID),
			"refresh_token": fmt.Sprintf("fake_refresh_token_for_user_%s", user.UUID),
			"user_info": map[string]interface{}{
				"uuid": user.UUID,
				"username": user.Username,
				"email": user.Email,
				"avatar": "", // User model doesn't have avatar field
				"create_time": user.CreatedAt,
			},
		},
	})
}

// RefreshTokenHandler handles token refresh
func RefreshTokenHandler(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	if req.RefreshToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Refresh token is required"})
		return
	}

	// In a real scenario, this would call Hydra to refresh the token
	// For now, we'll return a fake refreshed token
	
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg": "success",
		"data": map[string]string{
			"access_token": fmt.Sprintf("new_access_token_%d", time.Now().Unix()),
		},
	})
}

// AuthLogoutHandler handles user logout (to avoid conflict with Hydra's LogoutHandler)
func AuthLogoutHandler(c *gin.Context) {
	// In a real OAuth2 flow, this would call Hydra's logout endpoint
	// For now, we'll just confirm logout

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg": "success",
	})
}

// GetAsyncRoutesHandler gets the async routes for the user
func GetAsyncRoutesHandler(c *gin.Context) {
	// This would typically return dynamic routes based on user permissions
	// For now, returning sample routes that a user might have access to

	// Get user permissions to determine what routes they can access
	// In a real implementation, we would get the authenticated user from context
	// For now, we'll skip getting specific user and just return sample routes
	
	// For demo purposes, returning a sample route structure
	routes := []map[string]interface{}{
		{
			"path": "/dashboard",
			"name": "Dashboard",
			"component": "layout.index",
			"meta": map[string]interface{}{
				"title": "dashboard",
				"icon": "ep:house",
			},
			"children": []map[string]interface{}{
				{
					"path": "/dashboard/workplace",
					"name": "Workplace",
					"component": "/views/dashboard/workplace/index.vue",
					"meta": map[string]interface{}{
						"title": "workplace",
						"icon": "ep:house",
					},
				},
			},
		},
		{
			"path": "/user",
			"name": "User",
			"component": "layout.index",
			"meta": map[string]interface{}{
				"title": "userManagement",
				"icon": "ep:user",
			},
			"children": []map[string]interface{}{
				{
					"path": "/user/list",
					"name": "UserList",
					"component": "/views/system/user/index.vue",
					"meta": map[string]interface{}{
						"title": "userList",
						"icon": "ep:user",
					},
				},
			},
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg": "success",
		"data": routes,
	})
}

// GetAuthInfo gets the current authenticated user info
func GetAuthInfo(c *gin.Context) {
	// This should extract user info from the authenticated context
	// For now, we'll extract from a header or cookie as a temporary solution

	authHeader := c.GetHeader("Authorization")
	log.Printf("GetAuthInfo: Authorization header: %s", authHeader)

	if authHeader == "" {
		// Check for Authorization in cookie as well
		token, err := c.Cookie("access_token")
		log.Printf("GetAuthInfo: Cookie access_token: %s, error: %v", token, err)
		if err != nil || token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			return
		}
		authHeader = "Bearer " + token
	}

	// In a real scenario, we would validate the token with Hydra
	// For now, we'll simulate getting user info

	// Extract username from the token (this is just simulation)
	var uuid string
	log.Printf("GetAuthInfo: Processing token: %s", authHeader)

	if strings.Contains(authHeader, "fake_access_token_for_user_") || strings.Contains(authHeader, "fake_refresh_token_for_user_") {
		// Extract UUID from our simulated token
		parts := strings.Split(authHeader, "_")
		log.Printf("GetAuthInfo: Token parts: %v", parts)

		for i, part := range parts {
			if part == "for" && i+1 < len(parts) {
				uuid = parts[i+1] // next part after "for" should be "user"
				if i+2 < len(parts) {
					uuid = parts[i+2] // the actual UUID part
				}
				break
			} else if strings.Contains(part, "user") && strings.Contains(part, "-") {
				// Handle case where UUID is directly in the part
				uuid = strings.Split(part, ".")[0] // remove trailing part if present
				break
			}
		}

		// Alternative: Look for UUID-like pattern in the token
		if uuid == "" {
			// Extract the last part after the last underscore if it looks like a UUID
			if lastUnderscore := strings.LastIndex(authHeader, "_"); lastUnderscore != -1 {
				maybeUUID := authHeader[lastUnderscore+1:]
				// Check if it contains dashes indicating it might be a UUID
				if strings.Count(maybeUUID, "-") >= 4 && len(maybeUUID) == 36 {
					uuid = maybeUUID
				}
				log.Printf("GetAuthInfo: Extracted UUID from last part: %s", uuid)
			}
		}
		log.Printf("GetAuthInfo: Extracted UUID: %s", uuid)
	}

	// Get user details by UUID
	userService := &services.UserService{}
	user, err := userService.GetUserByUUID(uuid)
	if err != nil {
		log.Printf("GetAuthInfo: Failed to get user by UUID %s: %v", uuid, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user"})
		return
	}

	log.Printf("GetAuthInfo: Successfully retrieved user: %s", user.Username)

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg": "success",
		"data": map[string]interface{}{
			"uuid": user.UUID,
			"username": user.Username,
			"email": user.Email,
			"avatar": "", // User model doesn't have avatar field
			"create_time": user.CreatedAt,
		},
	})
}