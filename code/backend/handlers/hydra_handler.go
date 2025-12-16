package handlers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"vibe-backend/models"
	"vibe-backend/services"

	"github.com/gin-gonic/gin"
	hydra "github.com/ory/hydra-client-go/v2"
)

// HydraService 用于处理Hydra相关操作
type HydraService struct {
	adminClient *hydra.APIClient
}

// 创建Hydra管理客户端实例
func NewHydraService(adminURL string) *HydraService {
	// 配置Hydra管理API客户端
	configuration := hydra.NewConfiguration()
	configuration.Servers = []hydra.ServerConfiguration{
		{
			URL: adminURL, // Hydra admin API地址
		},
	}

	adminClient := hydra.NewAPIClient(configuration)

	return &HydraService{
		adminClient: adminClient,
	}
}

var hydraService *HydraService

// InitializeHydraService 初始化Hydra服务
func InitializeHydraService(adminURL string) {
	hydraService = NewHydraService(adminURL)
}

// LoginHandler 处理Hydra登录验证回调
func LoginHandler(c *gin.Context) {
	challenge := c.Param("challenge")

	// 获取登录请求
	loginRequest, _, err := hydraService.adminClient.OAuth2API.GetOAuth2LoginRequest(context.Background()).LoginChallenge(challenge).Execute()
	if err != nil {
		log.Printf("Error getting login request: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get login request"})
		return
	}

	// 检查请求是否已经处理过
	subject := loginRequest.GetSubject()
	if subject != "" {
		// 如果已经存在subject，直接确认登录
		acceptLoginRequest := hydra.NewAcceptOAuth2LoginRequest(subject)
		acceptLoginRequest.SetRemember(true)
		acceptLoginRequest.SetRememberFor(3600)

		confirmed, _, err := hydraService.adminClient.OAuth2API.AcceptOAuth2LoginRequest(context.Background()).LoginChallenge(challenge).AcceptOAuth2LoginRequest(*acceptLoginRequest).Execute()
		if err != nil {
			log.Printf("Error accepting login request: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to accept login request"})
			return
		}

		c.Redirect(http.StatusFound, confirmed.GetRedirectTo())
		return
	}

	// 从请求体获取用户名和密码（前端应先将用户凭证发送到这里）
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Method   string `json:"method"` // 登录方式
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		// 如果没有请求体，则返回登录页面URL（让前端重定向到登录页面）
		c.JSON(http.StatusOK, gin.H{
			"login_url": fmt.Sprintf("/login?challenge=%s", challenge),
		})
		return
	}

	// 验证用户凭证
	userService := &services.UserService{}
	user, err := userService.AuthenticateUser(models.UserLoginRequest{
		Username: req.Username,
		Password: req.Password,
	})

	if err != nil {
		// 拒绝登录请求
		rejectRequest := hydra.NewRejectOAuth2Request()
		rejectRequest.SetError("invalid_request")
		rejectRequest.SetErrorDebug("Invalid username or password")
		rejectRequest.SetErrorDescription("The provided credentials are invalid")
		rejectRequest.SetErrorHint("Check your username and password")
		rejectRequest.SetStatusCode(401)

		rejected, _, err := hydraService.adminClient.OAuth2API.RejectOAuth2LoginRequest(context.Background()).LoginChallenge(challenge).RejectOAuth2Request(*rejectRequest).Execute()
		if err != nil {
			log.Printf("Error rejecting login request: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reject login request"})
			return
		}

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid credentials",
			"redirect_to": rejected.GetRedirectTo(),
		})
		return
	}

	// 接受登录请求
	acceptLoginRequest := hydra.NewAcceptOAuth2LoginRequest(user.UUID) // 使用用户UUID作为subject
	acceptLoginRequest.SetRemember(true)
	acceptLoginRequest.SetRememberFor(3600)
	// 可以在这里添加额外的认证上下文
	// acceptLoginRequest.SetContext(map[string]interface{}{"username": user.Username})

	confirmed, _, err := hydraService.adminClient.OAuth2API.AcceptOAuth2LoginRequest(context.Background()).LoginChallenge(challenge).AcceptOAuth2LoginRequest(*acceptLoginRequest).Execute()
	if err != nil {
		log.Printf("Error accepting login request: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to accept login request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"redirect_to": confirmed.GetRedirectTo(),
	})
}

// ConsentHandler 处理Hydra授权同意回调
func ConsentHandler(c *gin.Context) {
	challenge := c.Param("challenge")

	// 获取同意请求
	consentRequest, _, err := hydraService.adminClient.OAuth2API.GetOAuth2ConsentRequest(context.Background()).ConsentChallenge(challenge).Execute()
	if err != nil {
		log.Printf("Error getting consent request: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get consent request"})
		return
	}

	// 检查是否已经处理过
	subject := consentRequest.GetSubject()
	if subject != "" {
		// 如果已经存在subject，直接确认同意
		acceptConsentRequest := hydra.NewAcceptOAuth2ConsentRequest()
		acceptConsentRequest.SetGrantScope(consentRequest.RequestedScope)
		acceptConsentRequest.SetRemember(true)
		acceptConsentRequest.SetRememberFor(3600)
		acceptConsentRequest.SetGrantAccessTokenAudience(consentRequest.RequestedAccessTokenAudience)

		confirmed, _, err := hydraService.adminClient.OAuth2API.AcceptOAuth2ConsentRequest(context.Background()).ConsentChallenge(challenge).AcceptOAuth2ConsentRequest(*acceptConsentRequest).Execute()
		if err != nil {
			log.Printf("Error accepting consent request: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to accept consent request"})
			return
		}

		c.Redirect(http.StatusFound, confirmed.GetRedirectTo())
		return
	}

	// 接受同意请求
	acceptConsentRequest := hydra.NewAcceptOAuth2ConsentRequest()
	acceptConsentRequest.SetGrantScope(consentRequest.RequestedScope)
	acceptConsentRequest.SetRemember(true)
	acceptConsentRequest.SetRememberFor(3600)
	acceptConsentRequest.SetGrantAccessTokenAudience(consentRequest.RequestedAccessTokenAudience)

	// 设置会话信息
	session := hydra.NewAcceptOAuth2ConsentRequestSession()
	session.SetAccessToken(map[string]interface{}{
		"username": subject,
	})
	session.SetIdToken(map[string]interface{}{
		"username": subject,
	})
	acceptConsentRequest.SetSession(*session)

	confirmed, _, err := hydraService.adminClient.OAuth2API.AcceptOAuth2ConsentRequest(context.Background()).ConsentChallenge(challenge).AcceptOAuth2ConsentRequest(*acceptConsentRequest).Execute()
	if err != nil {
		log.Printf("Error accepting consent request: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to accept consent request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"redirect_to": confirmed.GetRedirectTo(),
	})
}

// LogoutHandler 处理Hydra登出回调
func LogoutHandler(c *gin.Context) {
	// 处理登出逻辑
	// 这里可以添加清除会话等逻辑
	c.JSON(http.StatusOK, gin.H{"message": "Logout handled"})
}

// VerifyTokenHandler 验证Hydra签发的token
func VerifyTokenHandler(c *gin.Context) {
	var req struct {
		Token string `json:"token"`
		Audience string `json:"audience"`
		Scope []string `json:"scope"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 使用Hydra introspect API验证token
	introspection, _, err := hydraService.adminClient.OAuth2API.IntrospectOAuth2Token(context.Background()).Token(req.Token).Execute()
	if err != nil {
		log.Printf("Error introspecting token: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{"active": false})
		return
	}

	response := map[string]interface{}{
		"active": introspection.GetActive(),
	}

	if introspection.GetActive() {
		response["subject"] = introspection.GetSub()
		response["client_id"] = introspection.GetClientId()
		response["scope"] = introspection.GetScope()
		response["exp"] = introspection.GetExp()
	}

	c.JSON(http.StatusOK, response)
}

// CreateHydraClient 创建OAuth2客户端
func CreateHydraClient(c *gin.Context) {
	var req struct {
		ClientID     string   `json:"client_id"`
		ClientSecret string   `json:"client_secret"`
		RedirectURIs []string `json:"redirect_uris"`
		ResponseTypes []string `json:"response_types"`
		GrantTypes   []string `json:"grant_types"`
		Scope        string   `json:"scope"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	client := hydra.NewOAuth2Client()
	client.SetClientId(req.ClientID)
	client.SetClientSecret(req.ClientSecret)
	client.SetRedirectUris(req.RedirectURIs)
	client.SetResponseTypes(req.ResponseTypes)
	client.SetGrantTypes(req.GrantTypes)
	client.SetScope(req.Scope)
	client.SetTokenEndpointAuthMethod("client_secret_basic")

	createdClient, _, err := hydraService.adminClient.OAuth2API.CreateOAuth2Client(context.Background()).OAuth2Client(*client).Execute()
	if err != nil {
		log.Printf("Error creating OAuth2 client: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create OAuth2 client"})
		return
	}

	c.JSON(http.StatusCreated, createdClient)
}