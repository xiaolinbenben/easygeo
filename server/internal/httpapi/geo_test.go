package httpapi

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"fullstack-app-template/server/internal/alipay"
	"fullstack-app-template/server/internal/config"
)

func TestGeoPlansAndCreateRequiresAlipay(t *testing.T) {
	handler := testHandler(t)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/geo/plans", nil))
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"price_text":"59.9"`) || !strings.Contains(recorder.Body.String(), `"price_text":"399"`) || !strings.Contains(recorder.Body.String(), `"price_text":"999"`) {
		t.Fatalf("plans status = %d, body %s", recorder.Code, recorder.Body.String())
	}

	recorder = postJSON(handler, "/api/geo/campaigns", `{"product_url":"https://example.com","plan":"basic"}`)
	if recorder.Code != http.StatusServiceUnavailable || !strings.Contains(recorder.Body.String(), "未配置支付宝") {
		t.Fatalf("create without alipay status = %d, body %s", recorder.Code, recorder.Body.String())
	}
}

func TestCreateCampaignValidatesAndPays(t *testing.T) {
	handler, client := geoHandler(t)
	cases := []struct {
		body string
		want string
	}{
		{body: `{}`, want: "请填写产品链接"},
		{body: `{"product_url":"javascript:alert(1)","plan":"basic"}`, want: "产品链接需要以 http:// 或 https:// 开头"},
		{body: `{"product_url":"https://user:pass@example.com","plan":"basic"}`, want: "产品链接需要以 http:// 或 https:// 开头"},
		{body: `{"product_url":"https://example.com","market":"eu","plan":"basic"}`, want: "市场区域只能选择国内或全球"},
		{body: `{"product_url":"https://example.com","plan":"enterprise"}`, want: "请选择套餐"},
		{body: `{"product_url":"https://example.com","product_name":"` + strings.Repeat("名", 81) + `","plan":"basic"}`, want: "产品名称过长"},
	}
	for _, test := range cases {
		recorder := postJSON(handler, "/api/geo/campaigns", test.body)
		if recorder.Code != http.StatusBadRequest || !strings.Contains(recorder.Body.String(), test.want) {
			t.Fatalf("body %s status = %d, response %s", test.body, recorder.Code, recorder.Body.String())
		}
	}

	recorder := postJSON(handler, "/api/geo/campaigns", `{"product_url":"  https://example.com/item  ","product_name":" 示例 ","industry":"软件","market":" domestic ","plan":"basic"}`)
	payload := decodeData[struct {
		PublicCode string `json:"public_code"`
		EffectPath string `json:"effect_path"`
		PayURL     string `json:"pay_url"`
	}](t, recorder)
	if payload.EffectPath != "/effect/"+payload.PublicCode || !strings.HasPrefix(payload.PayURL, alipay.DefaultGateway+"?") {
		t.Fatalf("create payload = %+v", payload)
	}
	values := mustPayValues(t, payload.PayURL)
	if err := client.Verify(values); err != nil {
		t.Fatal(err)
	}
	if values.Get("notify_url") != "https://geo.example.com/api/alipay/notify" || values.Get("return_url") != "https://geo.example.com/api/geo/pay/return" {
		t.Fatalf("pay values = %v", values)
	}
	var biz map[string]string
	if err := json.Unmarshal([]byte(values.Get("biz_content")), &biz); err != nil {
		t.Fatal(err)
	}
	if biz["total_amount"] != "59.90" || biz["subject"] != "EasyGEO 基础效果运营" {
		t.Fatalf("biz = %#v", biz)
	}

	effect := httptest.NewRecorder()
	handler.ServeHTTP(effect, httptest.NewRequest(http.MethodGet, "/api/geo/campaigns/"+payload.PublicCode, nil))
	if effect.Code != http.StatusOK || strings.Contains(effect.Body.String(), "out_trade_no") || !strings.Contains(effect.Body.String(), `"status":"pending"`) || !strings.Contains(effect.Body.String(), "示例") {
		t.Fatalf("effect status = %d, body %s", effect.Code, effect.Body.String())
	}

	bad := signedAlipayForm(t, client, biz["out_trade_no"], "2026000000001", "59.90", "TRADE_SUCCESS")
	bad.Set("total_amount", "1.00")
	bad.Del("sign")
	sign, err := client.Sign(bad)
	if err != nil {
		t.Fatal(err)
	}
	bad.Set("sign", sign)
	notify := postForm(handler, "/api/alipay/notify", bad)
	if notify.Code != http.StatusOK || notify.Body.String() != "fail" {
		t.Fatalf("bad amount notify = %d %s", notify.Code, notify.Body.String())
	}

	unsigned := signedAlipayForm(t, client, biz["out_trade_no"], "2026000000001", "59.90", "TRADE_SUCCESS")
	unsigned.Set("sign", "not-a-signature")
	notify = postForm(handler, "/api/alipay/notify", unsigned)
	if notify.Body.String() != "fail" {
		t.Fatalf("bad sign notify = %s", notify.Body.String())
	}

	waiting := signedAlipayForm(t, client, biz["out_trade_no"], "2026000000001", "59.90", "WAIT_BUYER_PAY")
	notify = postForm(handler, "/api/alipay/notify", waiting)
	if notify.Body.String() != "success" {
		t.Fatalf("waiting notify = %s", notify.Body.String())
	}
	effect = httptest.NewRecorder()
	handler.ServeHTTP(effect, httptest.NewRequest(http.MethodGet, "/api/geo/campaigns/"+payload.PublicCode, nil))
	if !strings.Contains(effect.Body.String(), `"status":"pending"`) {
		t.Fatalf("still pending body %s", effect.Body.String())
	}

	paid := signedAlipayForm(t, client, biz["out_trade_no"], "2026000000001", "59.90", "TRADE_SUCCESS")
	notify = postForm(handler, "/api/alipay/notify", paid)
	if notify.Body.String() != "success" {
		t.Fatalf("paid notify = %s", notify.Body.String())
	}
	notify = postForm(handler, "/api/alipay/notify", paid)
	if notify.Body.String() != "success" {
		t.Fatalf("repeat notify = %s", notify.Body.String())
	}

	effect = httptest.NewRecorder()
	handler.ServeHTTP(effect, httptest.NewRequest(http.MethodGet, "/api/geo/campaigns/"+payload.PublicCode, nil))
	if !strings.Contains(effect.Body.String(), `"status":"paid"`) || !strings.Contains(effect.Body.String(), "已付款，人工运营中") {
		t.Fatalf("paid effect = %s", effect.Body.String())
	}

	anonymous := postJSON(handler, "/api/admin/geo/campaigns/effect", `{"id":1,"ai_view_count":3,"ai_citation_count":1,"effect_note":"豆包已引用"}`)
	if anonymous.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous update = %d %s", anonymous.Code, anonymous.Body.String())
	}
	cookies := loginAdmin(t, handler)
	list := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/admin/geo/campaigns", nil)
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	handler.ServeHTTP(list, request)
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), payload.PublicCode) || !strings.Contains(list.Body.String(), "https://geo.example.com/effect/") {
		t.Fatalf("admin list = %d %s", list.Code, list.Body.String())
	}
	var listed struct {
		Data struct {
			Campaigns []struct {
				ID uint `json:"id"`
			} `json:"campaigns"`
		} `json:"data"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Data.Campaigns) != 1 {
		t.Fatalf("campaigns = %+v", listed.Data.Campaigns)
	}
	update := postJSON(handler, "/api/admin/geo/campaigns/effect", fmt.Sprintf(`{"id":%d,"ai_view_count":12,"ai_citation_count":3,"effect_note":"豆包引用 2 次"}`, listed.Data.Campaigns[0].ID), cookies...)
	if update.Code != http.StatusOK {
		t.Fatalf("update = %d %s", update.Code, update.Body.String())
	}
	effect = httptest.NewRecorder()
	handler.ServeHTTP(effect, httptest.NewRequest(http.MethodGet, "/api/geo/campaigns/"+payload.PublicCode, nil))
	if !strings.Contains(effect.Body.String(), `"ai_view_count":12`) || !strings.Contains(effect.Body.String(), `"ai_citation_count":3`) || !strings.Contains(effect.Body.String(), "豆包引用 2 次") {
		t.Fatalf("updated effect = %s", effect.Body.String())
	}
	contact := postJSON(handler, "/api/geo/campaigns/"+payload.PublicCode+"/contact", `{"contact_type":"email","contact_value":"owner@example.com"}`)
	if contact.Code != http.StatusOK || !strings.Contains(contact.Body.String(), `"contact_text":"邮箱 owner@example.com"`) {
		t.Fatalf("contact = %d %s", contact.Code, contact.Body.String())
	}
}

func TestPayReturnRedirects(t *testing.T) {
	handler, client := geoHandler(t)
	recorder := postJSON(handler, "/api/geo/campaigns", `{"product_url":"https://example.com/global","market":"global","plan":"manual"}`)
	payload := decodeData[struct {
		PublicCode string `json:"public_code"`
		PayURL     string `json:"pay_url"`
	}](t, recorder)
	values := mustPayValues(t, payload.PayURL)
	var biz map[string]string
	if err := json.Unmarshal([]byte(values.Get("biz_content")), &biz); err != nil {
		t.Fatal(err)
	}
	form := signedAlipayForm(t, client, biz["out_trade_no"], "2026000000002", "999.00", "")
	form.Del("trade_status")
	form.Del("sign")
	sign, err := client.Sign(form)
	if err != nil {
		t.Fatal(err)
	}
	form.Set("sign", sign)
	returned := httptest.NewRecorder()
	handler.ServeHTTP(returned, httptest.NewRequest(http.MethodGet, "/api/geo/pay/return?"+form.Encode(), nil))
	if returned.Code != http.StatusFound || returned.Header().Get("Location") != "/effect/"+payload.PublicCode {
		t.Fatalf("return status = %d location %s body %s", returned.Code, returned.Header().Get("Location"), returned.Body.String())
	}
	effect := httptest.NewRecorder()
	handler.ServeHTTP(effect, httptest.NewRequest(http.MethodGet, "/api/geo/campaigns/"+payload.PublicCode, nil))
	if !strings.Contains(effect.Body.String(), `"status":"paid"`) || !strings.Contains(effect.Body.String(), "全球") {
		t.Fatalf("effect after return = %s", effect.Body.String())
	}
}

func TestUnpaidEffectCannotBeEdited(t *testing.T) {
	handler, _ := geoHandler(t)
	recorder := postJSON(handler, "/api/geo/campaigns", `{"product_url":"https://example.com","plan":"agent"}`)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "399.00") {
		t.Fatalf("agent create = %d %s", recorder.Code, recorder.Body.String())
	}
	cookies := loginAdmin(t, handler)
	update := postJSON(handler, "/api/admin/geo/campaigns/effect", `{"id":1,"ai_view_count":1,"ai_citation_count":1}`, cookies...)
	if update.Code != http.StatusBadRequest || !strings.Contains(update.Body.String(), "订单未付款") {
		t.Fatalf("unpaid update = %d %s", update.Code, update.Body.String())
	}
	var created struct {
		Data struct {
			PublicCode string `json:"public_code"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	contact := postJSON(handler, "/api/geo/campaigns/"+created.Data.PublicCode+"/contact", `{"contact_type":"phone","contact_value":"13800138000"}`)
	if contact.Code != http.StatusBadRequest || !strings.Contains(contact.Body.String(), "付款成功后才能填写联系方式") {
		t.Fatalf("unpaid contact = %d %s", contact.Code, contact.Body.String())
	}
}

func geoHandler(t *testing.T) (http.Handler, *alipay.Client) {
	t.Helper()
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	privateDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	publicDER, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	appID := "2021000000000000"
	privateText := base64.StdEncoding.EncodeToString(privateDER)
	publicText := base64.StdEncoding.EncodeToString(publicDER)
	client, err := alipay.New(appID, privateText, publicText, alipay.DefaultGateway)
	if err != nil {
		t.Fatal(err)
	}
	handler := testHandlerWithConfig(t, config.Config{
		AlipayAppID:      appID,
		AlipayPrivateKey: privateText,
		AlipayPublicKey:  publicText,
		AlipayGateway:    alipay.DefaultGateway,
		PublicBaseURL:    "https://geo.example.com",
	})
	return handler, client
}

func postJSON(handler http.Handler, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func postForm(handler http.Handler, path string, values url.Values) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func decodeData[T any](t *testing.T, recorder *httptest.ResponseRecorder) T {
	t.Helper()
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	var payload struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    T      `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.Success || payload.Message != "" {
		t.Fatalf("body = %s", recorder.Body.String())
	}
	return payload.Data
}

func mustPayValues(t *testing.T, payURL string) url.Values {
	t.Helper()
	parsed, err := url.Parse(payURL)
	if err != nil {
		t.Fatal(err)
	}
	values, err := url.ParseQuery(parsed.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	return values
}

func signedAlipayForm(t *testing.T, client *alipay.Client, outTradeNo, tradeNo, amount, status string) url.Values {
	t.Helper()
	values := url.Values{}
	values.Set("app_id", client.AppID)
	values.Set("out_trade_no", outTradeNo)
	values.Set("trade_no", tradeNo)
	values.Set("total_amount", amount)
	values.Set("trade_status", status)
	values.Set("charset", "utf-8")
	values.Set("sign_type", "RSA2")
	sign, err := client.Sign(values)
	if err != nil {
		t.Fatal(err)
	}
	values.Set("sign", sign)
	return values
}

func loginAdmin(t *testing.T, handler http.Handler) []*http.Cookie {
	t.Helper()
	recorder := postJSON(handler, "/api/admin/login", `{"username":"admin","password":"admin123"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("login status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	return recorder.Result().Cookies()
}
