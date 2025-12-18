package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"vibe-backend/config"
	"vibe-backend/models"
	"vibe-backend/services"
	"vibe-backend/utils"

	"github.com/gin-gonic/gin"
)

// LoginHandler handles the standard login endpoint
// This endpoint will initiate the OAuth2 login flow with Hydra
func StandardLoginHandler(c *gin.Context) {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}
	var req models.UserLoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Login error: failed to bind JSON: %v", err)
		utils.ErrorResponse(c, http.StatusBadRequest, nil, "Invalid request data")
		return
	}

	log.Printf("Login attempt for username: %s", req.Username)

	// Authenticate user credentials against our user database
	userService := &services.UserService{}
	user, err := userService.AuthenticateUser(req)
	if err != nil {
		log.Printf("Login failed for username: %s, error: %v", req.Username, err)
		utils.ErrorResponse(c, 401, nil, "Invalid username or password")
		return
	}

	log.Printf("User %s authenticated successfully with UUID: %s", user.Username, user.UUID)

	// In a real OAuth2 flow, we would redirect to Hydra login endpoint
	// But since the frontend expects a direct response, we'll need to initiate
	// the OAuth2 flow programmatically or provide a custom solution

	// For demo purposes, return user info similar to what frontend expects
	accessToken := fmt.Sprintf("fake_access_token_for_user_%s", user.UUID)
	refreshToken := fmt.Sprintf("fake_refresh_token_for_user_%s", user.UUID)

	responseData := map[string]interface{}{
		"access_token": accessToken,
		"refresh_token": refreshToken,
		"user_info": map[string]interface{}{
			"uuid": user.UUID,
			"username": user.Username,
			"email": user.Email,
			"avatar": "", // User model doesn't have avatar field
			"create_time": user.CreatedAt,
		},
	}

	// Set tokens in cookies for automatic inclusion in subsequent requests
	c.SetCookie(cfg.AccessTokenName, accessToken, 3600, "/", "", false, true) // HttpOnly
	c.SetCookie(cfg.RefershTokenName, refreshToken, 3600*24*7, "/", "", false, true) // HttpOnly, 7 days

	utils.SuccessResponse(c, responseData, "success")
}

// RefreshTokenHandler handles token refresh
func RefreshTokenHandler(c *gin.Context) {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	// 尝试从cookie获取
	refreshToken, err2 := c.Cookie(cfg.RefershTokenName)
	if err2 != nil {
		fmt.Println("Error getting refresh token from request body:", err2)
		utils.ErrorResponse(c, http.StatusBadRequest, nil, "Refresh token is required")
		return
	}
	fmt.Println("Successfully got refresh token from cookie:", refreshToken)
	// 不管是哪种方式获取的，都将refresh token用于后续处理
	req.RefreshToken = refreshToken

	if req.RefreshToken == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, nil, "Refresh token is required")
		return
	}

	// In a real scenario, this would call Hydra to refresh the token
	// For now, we'll return a fake refreshed token

	// 为了保持一致性，我们也返回新的refresh_token
	newRefreshToken := fmt.Sprintf("fake_refresh_token_for_user_%d", time.Now().Unix())

	responseData := map[string]string{
		"access_token": fmt.Sprintf("new_access_token_%d", time.Now().Unix()),
		"refresh_token": newRefreshToken,
	}

	fmt.Println("Successfully refreshed token:", responseData["access_token"])
	utils.SuccessResponse(c, responseData, "success")
}

// AuthLogoutHandler handles user logout (to avoid conflict with Hydra's LogoutHandler)
func AuthLogoutHandler(c *gin.Context) {
	// In a real OAuth2 flow, this would call Hydra's logout endpoint
	// For now, we'll just confirm logout

	utils.SuccessResponse(c, nil, "success")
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

	utils.SuccessResponse(c, routes, "success")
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
			utils.ErrorResponse(c, 401, nil, "Authentication required")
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
		utils.ErrorResponse(c, 500, nil, "Failed to get user")
		return
	}

	log.Printf("GetAuthInfo: Successfully retrieved user: %s", user.Username)

	utils.SuccessResponse(c, map[string]interface{}{
		"uuid": user.UUID,
		"username": user.Username,
		"email": user.Email,
		"avatar": "", // User model doesn't have avatar field
		"create_time": user.CreatedAt,
	}, "success")
}