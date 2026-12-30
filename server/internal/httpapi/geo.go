package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"fullstack-app-template/server/internal/alipay"
	"fullstack-app-template/server/internal/config"
	"fullstack-app-template/server/internal/model"
	"fullstack-app-template/server/internal/response"
	"fullstack-app-template/server/internal/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	maxProductURL = 2048
	maxShortText  = 80
	maxEffectNote = 500
	maxAICount    = 1_000_000_000
)

func registerGeoRoutes(engine *gin.Engine, db *gorm.DB, cfg config.Config) error {
	client, err := openAlipay(cfg)
	if err != nil {
		return err
	}
	campaigns := store.NewCampaignStore(db)
	engine.GET("/api/geo/plans", func(c *gin.Context) {
		plans := make([]gin.H, 0, len(model.Plans()))
		for _, plan := range model.Plans() {
			plans = append(plans, gin.H{
				"code":         plan.Code,
				"name":         plan.Name,
				"description":  plan.Description,
				"price_text":   model.PriceText(plan.AmountCents),
				"amount_cents": plan.AmountCents,
			})
		}
		response.OK(c, gin.H{"plans": plans})
	})
	engine.POST("/api/geo/campaigns", func(c *gin.Context) {
		createCampaign(c, campaigns, client, cfg.PublicBaseURL)
	})
	engine.GET("/api/geo/campaigns/:code", func(c *gin.Context) {
		row, ok := loadPublicCampaign(c, campaigns)
		if !ok {
			return
		}
		response.OK(c, publicCampaignJSON(row))
	})
	engine.POST("/api/geo/campaigns/:code/contact", func(c *gin.Context) {
		saveCampaignContact(c, campaigns)
	})
	engine.GET("/api/geo/pay/return", func(c *gin.Context) {
		handlePayReturn(c, campaigns, client)
	})
	engine.POST("/api/alipay/notify", func(c *gin.Context) {
		handleAlipayNotify(c, campaigns, client)
	})
	engine.GET("/api/admin/geo/campaigns", func(c *gin.Context) {
		if !requireAdmin(c, cfg.EncryptionKey) {
			return
		}
		rows, err := campaigns.List(c.Request.Context())
		if err != nil {
			log.Printf("查询 GEO 订单失败: %v", err)
			response.Error(c, http.StatusInternalServerError, "服务器内部错误")
			return
		}
		items := make([]gin.H, 0, len(rows))
		for _, row := range rows {
			items = append(items, adminCampaignJSON(row, cfg.PublicBaseURL))
		}
		response.OK(c, gin.H{"campaigns": items})
	})
	engine.POST("/api/admin/geo/campaigns/effect", func(c *gin.Context) {
		if !requireAdmin(c, cfg.EncryptionKey) {
			return
		}
		updateCampaignEffect(c, campaigns)
	})
	return nil
}

func openAlipay(cfg config.Config) (*alipay.Client, error) {
	if cfg.AlipayAppID == "" {
		return nil, nil
	}
	return alipay.New(cfg.AlipayAppID, cfg.AlipayPrivateKey, cfg.AlipayPublicKey, cfg.AlipayGateway)
}

type createCampaignRequest struct {
	ProductURL  string `json:"product_url"`
	ProductName string `json:"product_name"`
	Industry    string `json:"industry"`
	Market      string `json:"market"`
	Supplement  string `json:"supplement"`
	Plan        string `json:"plan"`
}

func createCampaign(c *gin.Context, campaigns store.CampaignStore, client *alipay.Client, publicBase string) {
	if client == nil || publicBase == "" {
		response.Error(c, http.StatusServiceUnavailable, "未配置支付宝")
		return
	}
	var req createCampaignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	input, message := normalizeCampaignInput(req)
	if message != "" {
		response.Error(c, http.StatusBadRequest, message)
		return
	}
	row, payURL, err := insertCampaign(c, campaigns, client, publicBase, input)
	if err != nil {
		log.Printf("创建 GEO 订单失败: %v", err)
		response.Error(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	response.OK(c, gin.H{
		"public_code": row.PublicCode,
		"effect_path": "/effect/" + row.PublicCode,
		"pay_url":     payURL,
	})
}

type campaignInput struct {
	ProductURL  string
	ProductName string
	Industry    string
	Market      string
	Supplement  string
	Plan        model.Plan
}

func normalizeCampaignInput(req createCampaignRequest) (campaignInput, string) {
	productURL, message := cleanProductURL(req.ProductURL)
	if message != "" {
		return campaignInput{}, message
	}
	productName, message := cleanOptional(req.ProductName, maxShortText, "产品名称")
	if message != "" {
		return campaignInput{}, message
	}
	industry, message := cleanOptional(req.Industry, maxShortText, "所属行业")
	if message != "" {
		return campaignInput{}, message
	}
	supplement, message := cleanOptional(req.Supplement, maxEffectNote, "补充信息")
	if message != "" {
		return campaignInput{}, message
	}
	market := strings.TrimSpace(req.Market)
	switch market {
	case "", model.MarketDomestic, model.MarketGlobal:
	default:
		return campaignInput{}, "市场区域只能选择国内或全球"
	}
	plan, ok := model.FindPlan(strings.TrimSpace(req.Plan))
	if !ok {
		return campaignInput{}, "请选择套餐"
	}
	return campaignInput{
		ProductURL:  productURL,
		ProductName: productName,
		Industry:    industry,
		Market:      market,
		Supplement:  supplement,
		Plan:        plan,
	}, ""
}

func cleanProductURL(raw string) (string, string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "请填写产品链接"
	}
	if utf8.RuneCountInString(raw) > maxProductURL || strings.ContainsAny(raw, " \t\r\n") {
		return "", "产品链接过长或格式不正确"
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.Hostname() == "" || parsed.User != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", "产品链接需要以 http:// 或 https:// 开头"
	}
	return raw, ""
}

func cleanOptional(raw string, max int, label string) (string, string) {
	raw = strings.TrimSpace(raw)
	if utf8.RuneCountInString(raw) > max {
		return "", label + "过长"
	}
	return raw, ""
}

func insertCampaign(c *gin.Context, campaigns store.CampaignStore, client *alipay.Client, publicBase string, input campaignInput) (model.Campaign, string, error) {
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		code, err := randomHex(8)
		if err != nil {
			return model.Campaign{}, "", err
		}
		tradeNo, err := newOutTradeNo()
		if err != nil {
			return model.Campaign{}, "", err
		}
		payURL, err := client.PagePayURL(alipay.PagePayRequest{
			OutTradeNo:  tradeNo,
			TotalAmount: model.FormatAlipayAmount(input.Plan.AmountCents),
			Subject:     input.Plan.Subject,
			NotifyURL:   publicBase + "/api/alipay/notify",
			ReturnURL:   publicBase + "/api/geo/pay/return",
		}, time.Now())
		if err != nil {
			return model.Campaign{}, "", err
		}
		row := model.Campaign{
			PublicCode:  code,
			OutTradeNo:  tradeNo,
			ProductURL:  input.ProductURL,
			ProductName: input.ProductName,
			Industry:    input.Industry,
			Market:      input.Market,
			Supplement:  input.Supplement,
			Plan:        input.Plan.Code,
			AmountCents: input.Plan.AmountCents,
			Status:      model.CampaignPending,
		}
		last = campaigns.Create(c.Request.Context(), &row)
		if last == nil {
			return row, payURL, nil
		}
		if !store.IsUniqueViolation(last) {
			return model.Campaign{}, "", last
		}
	}
	return model.Campaign{}, "", last
}

func loadPublicCampaign(c *gin.Context, campaigns store.CampaignStore) (model.Campaign, bool) {
	code := strings.ToLower(c.Param("code"))
	if !validPublicCode(code) {
		response.Error(c, http.StatusNotFound, "找不到这条 GEO 记录")
		return model.Campaign{}, false
	}
	row, err := campaigns.ByPublicCode(c.Request.Context(), code)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(c, http.StatusNotFound, "找不到这条 GEO 记录")
		return model.Campaign{}, false
	}
	if err != nil {
		log.Printf("查询 GEO 效果失败: %v", err)
		response.Error(c, http.StatusInternalServerError, "服务器内部错误")
		return model.Campaign{}, false
	}
	return row, true
}

func handlePayReturn(c *gin.Context, campaigns store.CampaignStore, client *alipay.Client) {
	if client == nil {
		response.Error(c, http.StatusServiceUnavailable, "未配置支付宝")
		return
	}
	values := c.Request.URL.Query()
	if err := client.Verify(values); err != nil {
		response.Error(c, http.StatusBadRequest, "支付宝回跳验签失败")
		return
	}
	row, err := applyPayment(c, campaigns, client, values, false)
	if err != nil {
		writePaymentError(c, err)
		return
	}
	c.Redirect(http.StatusFound, "/effect/"+row.PublicCode)
}

func handleAlipayNotify(c *gin.Context, campaigns store.CampaignStore, client *alipay.Client) {
	// 支付宝要求通知响应正文是 success 或 fail，不能用统一 JSON。
	if client == nil {
		c.String(http.StatusOK, "fail")
		return
	}
	if err := c.Request.ParseForm(); err != nil {
		c.String(http.StatusOK, "fail")
		return
	}
	values := c.Request.PostForm
	if err := client.Verify(values); err != nil {
		log.Printf("支付宝通知验签失败")
		c.String(http.StatusOK, "fail")
		return
	}
	if values.Get("app_id") != client.AppID {
		c.String(http.StatusOK, "fail")
		return
	}
	status := values.Get("trade_status")
	if status != "TRADE_SUCCESS" && status != "TRADE_FINISHED" {
		c.String(http.StatusOK, "success")
		return
	}
	if _, err := applyPayment(c, campaigns, client, values, true); err != nil {
		log.Printf("支付宝通知处理失败: %v", err)
		c.String(http.StatusOK, "fail")
		return
	}
	c.String(http.StatusOK, "success")
}

func applyPayment(c *gin.Context, campaigns store.CampaignStore, client *alipay.Client, values url.Values, paid bool) (model.Campaign, error) {
	if values.Get("app_id") != client.AppID {
		return model.Campaign{}, errAlipayAppID
	}
	outTradeNo := strings.TrimSpace(values.Get("out_trade_no"))
	if outTradeNo == "" {
		return model.Campaign{}, gorm.ErrRecordNotFound
	}
	tradeNo := strings.TrimSpace(values.Get("trade_no"))
	amount := strings.TrimSpace(values.Get("total_amount"))
	if paid || (tradeNo != "" && amount != "") {
		if tradeNo == "" || amount == "" {
			return model.Campaign{}, errAlipayTrade
		}
		cents, err := model.ParseCents(amount)
		if err != nil {
			return model.Campaign{}, store.ErrAmountMismatch
		}
		if err := campaigns.MarkPaid(c.Request.Context(), outTradeNo, tradeNo, cents); err != nil {
			return model.Campaign{}, err
		}
	}
	return campaigns.ByOutTradeNo(c.Request.Context(), outTradeNo)
}

var (
	errAlipayAppID = errors.New("支付宝应用不匹配")
	errAlipayTrade = errors.New("支付宝交易参数不完整")
)

func writePaymentError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		response.Error(c, http.StatusNotFound, "找不到这条 GEO 记录")
	case errors.Is(err, store.ErrAmountMismatch):
		response.Error(c, http.StatusBadRequest, "支付金额不一致")
	case errors.Is(err, errAlipayAppID), errors.Is(err, errAlipayTrade):
		response.Error(c, http.StatusBadRequest, "支付宝回跳参数不正确")
	default:
		log.Printf("处理支付宝回跳失败: %v", err)
		response.Error(c, http.StatusInternalServerError, "服务器内部错误")
	}
}

type updateEffectRequest struct {
	ID              uint   `json:"id"`
	AIViewCount     int64  `json:"ai_view_count"`
	AICitationCount int64  `json:"ai_citation_count"`
	EffectNote      string `json:"effect_note"`
}

func updateCampaignEffect(c *gin.Context, campaigns store.CampaignStore) {
	var req updateEffectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	if req.ID == 0 {
		response.Error(c, http.StatusBadRequest, "请选择订单")
		return
	}
	if req.AIViewCount < 0 || req.AICitationCount < 0 {
		response.Error(c, http.StatusBadRequest, "次数不能为负数")
		return
	}
	if req.AIViewCount > maxAICount || req.AICitationCount > maxAICount {
		response.Error(c, http.StatusBadRequest, "次数过大")
		return
	}
	note, message := cleanOptional(req.EffectNote, maxEffectNote, "运营说明")
	if message != "" {
		response.Error(c, http.StatusBadRequest, message)
		return
	}
	err := campaigns.UpdateEffect(c.Request.Context(), req.ID, req.AIViewCount, req.AICitationCount, note)
	if errors.Is(err, store.ErrNotPaid) {
		response.Error(c, http.StatusBadRequest, "订单未付款，不能录入效果")
		return
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(c, http.StatusNotFound, "找不到这条 GEO 记录")
		return
	}
	if err != nil {
		log.Printf("录入 GEO 效果失败: %v", err)
		response.Error(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	response.OK(c, gin.H{})
}

type contactRequest struct {
	ContactType  string `json:"contact_type"`
	ContactValue string `json:"contact_value"`
}

func saveCampaignContact(c *gin.Context, campaigns store.CampaignStore) {
	code := strings.ToLower(c.Param("code"))
	if !validPublicCode(code) {
		response.Error(c, http.StatusNotFound, "找不到这条 GEO 记录")
		return
	}
	var req contactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	contactType, contactValue, message := cleanContact(req.ContactType, req.ContactValue)
	if message != "" {
		response.Error(c, http.StatusBadRequest, message)
		return
	}
	err := campaigns.UpdateContact(c.Request.Context(), code, contactType, contactValue)
	if errors.Is(err, store.ErrNotPaid) {
		response.Error(c, http.StatusBadRequest, "付款成功后才能填写联系方式")
		return
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(c, http.StatusNotFound, "找不到这条 GEO 记录")
		return
	}
	if err != nil {
		log.Printf("保存联系方式失败: %v", err)
		response.Error(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	row, err := campaigns.ByPublicCode(c.Request.Context(), code)
	if err != nil {
		log.Printf("查询联系方式失败: %v", err)
		response.Error(c, http.StatusInternalServerError, "服务器内部错误")
		return
	}
	response.OK(c, publicCampaignJSON(row))
}

func cleanContact(kind, value string) (string, string, string) {
	kind = strings.TrimSpace(kind)
	value = strings.TrimSpace(value)
	switch kind {
	case model.ContactEmail:
		if value == "" || utf8.RuneCountInString(value) > maxShortText || strings.ContainsAny(value, " \t\r\n") || strings.Count(value, "@") != 1 {
			return "", "", "请填写有效的邮箱"
		}
		name, domain, _ := strings.Cut(value, "@")
		if name == "" || !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
			return "", "", "请填写有效的邮箱"
		}
		return kind, value, ""
	case model.ContactPhone:
		if value == "" || utf8.RuneCountInString(value) > maxShortText {
			return "", "", "请填写有效的电话"
		}
		digits := 0
		for _, r := range value {
			switch {
			case r >= '0' && r <= '9':
				digits++
			case r == '+' || r == '-' || r == ' ':
			default:
				return "", "", "请填写有效的电话"
			}
		}
		if digits < 6 || digits > 20 || strings.Count(value, "+") > 1 || (strings.Contains(value, "+") && !strings.HasPrefix(value, "+")) {
			return "", "", "请填写有效的电话"
		}
		return kind, value, ""
	default:
		return "", "", "请选择邮箱或电话"
	}
}

func requireAdmin(c *gin.Context, encryptionKey string) bool {
	if _, ok := currentAdmin(c, encryptionKey); ok {
		return true
	}
	response.Error(c, http.StatusUnauthorized, "未登录")
	return false
}

func publicCampaignJSON(row model.Campaign) gin.H {
	plan, _ := model.FindPlan(row.Plan)
	return gin.H{
		"public_code":       row.PublicCode,
		"product_url":       row.ProductURL,
		"product_name":      row.ProductName,
		"industry":          row.Industry,
		"market":            row.Market,
		"market_text":       marketText(row.Market),
		"supplement":        row.Supplement,
		"contact_type":      row.ContactType,
		"contact_value":     row.ContactValue,
		"contact_text":      contactText(row.ContactType, row.ContactValue),
		"plan":              row.Plan,
		"plan_name":         plan.Name,
		"status":            row.Status,
		"status_text":       statusText(row.Status),
		"ai_view_count":     row.AIViewCount,
		"ai_citation_count": row.AICitationCount,
		"effect_note":       row.EffectNote,
		"effect_path":       "/effect/" + row.PublicCode,
		"created_at":        row.CreatedAt,
		"updated_at":        row.UpdatedAt,
	}
}

func adminCampaignJSON(row model.Campaign, publicBase string) gin.H {
	data := publicCampaignJSON(row)
	data["id"] = row.ID
	data["amount_cents"] = row.AmountCents
	data["amount_text"] = model.PriceText(row.AmountCents)
	data["out_trade_no"] = row.OutTradeNo
	data["alipay_trade_no"] = row.AlipayTradeNo
	if row.PaidAt != nil {
		data["paid_at"] = row.PaidAt
	}
	if publicBase != "" {
		data["effect_url"] = publicBase + "/effect/" + row.PublicCode
	}
	return data
}

func marketText(market string) string {
	switch market {
	case model.MarketDomestic:
		return "国内"
	case model.MarketGlobal:
		return "全球"
	default:
		return "未选择"
	}
}

func contactText(kind, value string) string {
	switch kind {
	case model.ContactEmail:
		return "邮箱 " + value
	case model.ContactPhone:
		return "电话 " + value
	default:
		return ""
	}
}

func statusText(status string) string {
	if status == model.CampaignPaid {
		return "已付款，人工运营中"
	}
	return "待付款"
}

func validPublicCode(code string) bool {
	if len(code) != 16 {
		return false
	}
	for _, r := range code {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') {
			continue
		}
		return false
	}
	return true
}

func randomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func newOutTradeNo() (string, error) {
	suffix, err := randomHex(8)
	if err != nil {
		return "", err
	}
	return "geo" + time.Now().Format("20060102150405") + suffix, nil
}
