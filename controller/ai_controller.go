package controller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// 火山配置
const (
	VolcAPIKey = "ark-cf378d3c-096d-46a6-9143-28680f65af13-8abdf"
	VolcModel  = "doubao-seed-2-0-pro-260215"
	VolcURL    = "https://ark.cn-beijing.volces.com/api/v3/chat/completions" // ✅ 修正为正确的端点
)

// GenerateLearningPlan AI学习计划生成
func GenerateLearningPlan(w http.ResponseWriter, r *http.Request) {
	// 1. 设置响应头（CORS由中间件处理）
	w.Header().Set("Content-Type", "application/json")

	// 2. 只接受POST（OPTIONS由中间件处理）
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		errResp, _ := json.Marshal(map[string]string{"error": "仅支持POST请求"})
		w.Write(errResp)
		return
	}

	// 3. 读取请求体并检查
	bodyData, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		errResp, _ := json.Marshal(map[string]string{"error": "读取请求体失败：" + err.Error()})
		w.Write(errResp)
		return
	}

	// 检查请求体是否为空
	if len(bodyData) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		errResp, _ := json.Marshal(map[string]string{"error": "请求体不能为空"})
		w.Write(errResp)
		return
	}

	// 清理请求体：移除开头的非JSON字符（处理某些工具添加的"Body (JSON):"等前缀）
	bodyStr := string(bodyData)
	// 找到第一个 '{' 或 '[' 的位置，从那里开始解析
	startIdx := -1
	for i, ch := range bodyStr {
		if ch == '{' || ch == '[' {
			startIdx = i
			break
		}
	}
	if startIdx != -1 {
		bodyStr = bodyStr[startIdx:]
	}
	bodyData = []byte(bodyStr)

	// 4. 解析参数
	type Request struct {
		Goal string `json:"goal"`
		Days int    `json:"days"`
	}
	var req Request
	if err := json.Unmarshal(bodyData, &req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		// 输出原始请求体内容用于调试（只取前100个字符）
		bodyPreview := string(bodyData)
		if len(bodyPreview) > 100 {
			bodyPreview = bodyPreview[:100] + "..."
		}
		errResp, _ := json.Marshal(map[string]string{"error": "参数解析失败：" + err.Error(), "received": bodyPreview})
		w.Write(errResp)
		return
	}

	// 4. 参数校验
	if req.Goal == "" {
		w.WriteHeader(http.StatusBadRequest)
		errResp, _ := json.Marshal(map[string]string{"error": "目标不能为空"})
		w.Write(errResp)
		return
	}
	if req.Days <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		errResp, _ := json.Marshal(map[string]string{"error": "天数必须大于0"})
		w.Write(errResp)
		return
	}

	// 6. 构造提示词
	prompt := fmt.Sprintf(`生成%d天学习计划，目标：%s
只返回纯JSON数组，格式：[{"name":"第1天：xxx","description":"xxx","priority":"高"}]
不要多余文字、不要解释`, req.Days, req.Goal)

	// 7. 构造火山引擎请求体（OpenAI兼容格式）
	bodyMap := map[string]interface{}{
		"model": VolcModel,
		"messages": []interface{}{
			map[string]interface{}{
				"role":    "user",
				"content": prompt,
			},
		},
	}
	jsonData, err := json.Marshal(bodyMap)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		errResp, _ := json.Marshal(map[string]string{"error": "构造请求失败"})
		w.Write(errResp)
		return
	}

	// 8. 发送请求到火山引擎
	reqAI, err := http.NewRequest("POST", VolcURL, bytes.NewBuffer(jsonData))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		errResp, _ := json.Marshal(map[string]string{"error": "创建请求失败"})
		w.Write(errResp)
		return
	}
	reqAI.Header.Set("Authorization", "Bearer "+VolcAPIKey)
	reqAI.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(reqAI)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		errResp, _ := json.Marshal(map[string]string{"error": "调用AI失败：" + err.Error()})
		w.Write(errResp)
		return
	}
	defer resp.Body.Close()

	// 9. 检查火山返回状态
	if resp.StatusCode != http.StatusOK {
		// 正确读取错误响应体
		buf := new(bytes.Buffer)
		buf.ReadFrom(resp.Body)
		errorBody := buf.String()
		w.WriteHeader(http.StatusInternalServerError)
		errResp, _ := json.Marshal(map[string]string{"error": "AI服务返回异常，状态码：" + fmt.Sprint(resp.StatusCode) + "，错误信息：" + errorBody})
		w.Write(errResp)
		return
	}

	// 10. 解析火山返回（正确的火山格式）
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		errResp, _ := json.Marshal(map[string]string{"error": "解析AI返回失败"})
		w.Write(errResp)
		return
	}

	// 火山引擎返回格式：result → choices → [0] → message → content
	choices, ok := result["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		w.WriteHeader(http.StatusInternalServerError)
		errResp, _ := json.Marshal(map[string]string{"error": "AI无返回内容"})
		w.Write(errResp)
		return
	}

	choice := choices[0].(map[string]interface{})
	message, ok := choice["message"].(map[string]interface{})
	if !ok {
		w.WriteHeader(http.StatusInternalServerError)
		errResp, _ := json.Marshal(map[string]string{"error": "AI返回格式错误"})
		w.Write(errResp)
		return
	}

	content, ok := message["content"].(string)
	if !ok || content == "" {
		w.WriteHeader(http.StatusInternalServerError)
		errResp, _ := json.Marshal(map[string]string{"error": "AI返回内容为空"})
		w.Write(errResp)
		return
	}

	// 11. 成功返回
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(content))
}
