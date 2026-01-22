package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx       context.Context
	dataDir   string
	apiConfig *APIConfig
}

// APIConfig API 配置
type APIConfig struct {
	APIEndpoint string `json:"apiEndpoint"`
	APIKey      string `json:"apiKey"`
	Model       string `json:"model"`
	Timeout     int    `json:"timeout"`
}

// HistoryItem 历史记录项
type HistoryItem struct {
	ID              string   `json:"id"`
	Timestamp       string   `json:"timestamp"`
	Prompt          string   `json:"prompt"`
	Model           string   `json:"model,omitempty"`           // 新增：记录使用的模型
	ReferenceImage  string   `json:"referenceImage,omitempty"`  // 保留兼容性
	ReferenceImages []string `json:"referenceImages,omitempty"` // 新增：多图支持
	OutputImages    []string `json:"outputImages"`
	AspectRatio     string   `json:"aspectRatio"`
	Resolution      string   `json:"resolution"`
	Status          string   `json:"status"`
	RawResponse     string   `json:"raw_response,omitempty"` // 新增：保存 API 原始响应
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.initDataDir()
	a.loadAPIConfig()
}

// initDataDir 初始化数据目录
func (a *App) initDataDir() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}

	a.dataDir = filepath.Join(homeDir, "Library", "Application Support", "AI-Studio")

	// 创建必要的目录
	dirs := []string{
		a.dataDir,
		filepath.Join(a.dataDir, "uploads"),
		filepath.Join(a.dataDir, "outputs"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			panic(err)
		}
	}

	// 确保 history.json 存在
	historyPath := filepath.Join(a.dataDir, "history.json")
	if _, err := os.Stat(historyPath); os.IsNotExist(err) {
		emptyHistory := []HistoryItem{}
		data, _ := json.Marshal(emptyHistory)
		ioutil.WriteFile(historyPath, data, 0644)
	}
}

// loadAPIConfig 加载 API 配置
func (a *App) loadAPIConfig() {
	// 默认配置
	a.apiConfig = &APIConfig{
		APIEndpoint: "https://api.apimart.ai/v1/images/generations",
		APIKey:      "",
		Model:       "gemini-3-pro-image-preview",
		Timeout:     60,
	}

	// 优先从数据目录读取
	configPath := filepath.Join(a.dataDir, "api_config.json")
	if data, err := ioutil.ReadFile(configPath); err == nil {
		json.Unmarshal(data, a.apiConfig)
		return
	}

	// 退而求其次从当前目录读取（兼容旧版或初始化）
	if data, err := ioutil.ReadFile("api_config.json"); err == nil {
		json.Unmarshal(data, a.apiConfig)
	}
}

// GetAPIKey 获取当前 API Key
func (a *App) GetAPIKey() string {
	if a.apiConfig != nil {
		return a.apiConfig.APIKey
	}
	return ""
}

// SaveAPIKey 保存 API Key
func (a *App) SaveAPIKey(key string) error {
	if a.apiConfig == nil {
		a.loadAPIConfig()
	}

	a.apiConfig.APIKey = key

	// 保存到文件
	data, err := json.MarshalIndent(a.apiConfig, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile(filepath.Join(a.dataDir, "api_config.json"), data, 0644)
}

// UploadImage 上传并保存图片
func (a *App) UploadImage(base64Data string) (string, error) {
	// 移除 base64 前缀
	parts := strings.Split(base64Data, ",")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid base64 data")
	}

	imageData, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return "", err
	}

	// 生成文件名
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("upload_%s.jpg", timestamp)
	filePath := filepath.Join(a.dataDir, "uploads", filename)

	// 保存文件
	if err := ioutil.WriteFile(filePath, imageData, 0644); err != nil {
		return "", err
	}

	return filePath, nil
}

// GetImage 读取图片并返回 base64
func (a *App) GetImage(path string) (string, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return "", err
	}

	// Determine mime type
	mimeType := http.DetectContentType(data)
	base64Data := base64.StdEncoding.EncodeToString(data)

	return fmt.Sprintf("data:%s;base64,%s", mimeType, base64Data), nil
}

// GetHistory 获取历史记录
func (a *App) GetHistory() (string, error) {
	historyPath := filepath.Join(a.dataDir, "history.json")
	data, err := ioutil.ReadFile(historyPath)
	if err != nil {
		return "[]", nil
	}
	return string(data), nil
}

// SaveHistory 保存历史记录
func (a *App) SaveHistory(itemJSON string) error {
	var newItem HistoryItem
	if err := json.Unmarshal([]byte(itemJSON), &newItem); err != nil {
		return err
	}

	// 读取现有历史
	historyPath := filepath.Join(a.dataDir, "history.json")
	data, err := ioutil.ReadFile(historyPath)
	if err != nil {
		data = []byte("[]")
	}

	var history []HistoryItem
	json.Unmarshal(data, &history)

	// 添加新记录到开头
	history = append([]HistoryItem{newItem}, history...)

	// 保存
	data, err = json.MarshalIndent(history, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile(historyPath, data, 0644)
}

// DeleteHistoryItem 删除历史记录项
func (a *App) DeleteHistoryItem(id string) error {
	msg := fmt.Sprintf("Attempting to delete history item with ID: [%s]", id)
	fmt.Println(msg)

	historyPath := filepath.Join(a.dataDir, "history.json")
	fmt.Printf("Reading history from: %s\n", historyPath)

	data, err := ioutil.ReadFile(historyPath)
	if err != nil {
		fmt.Printf("Error reading history file: %v\n", err)
		return fmt.Errorf("读取历史文件失败: %v", err)
	}

	var history []HistoryItem
	if err := json.Unmarshal(data, &history); err != nil {
		fmt.Printf("Error unmarshaling history: %v\n", err)
		return fmt.Errorf("解析历史数据失败: %v", err)
	}

	fmt.Printf("Current history count: %d\n", len(history))

	// 过滤掉要删除的项
	newHistory := []HistoryItem{}
	deleted := false
	for _, item := range history {
		// 增加去空格后的对比，增强稳定性
		if strings.TrimSpace(item.ID) != strings.TrimSpace(id) {
			newHistory = append(newHistory, item)
		} else {
			deleted = true
			fmt.Printf("Found item to delete: %s\n", id)
		}
	}

	if !deleted {
		warnMsg := fmt.Sprintf("Warning: Item with ID %s not found in history", id)
		fmt.Println(warnMsg)
		return nil
	}

	// 保存
	data, err = json.MarshalIndent(newHistory, "", "  ")
	if err != nil {
		return err
	}

	fmt.Printf("Saving new history with %d items\n", len(newHistory))
	if err := ioutil.WriteFile(historyPath, data, 0644); err != nil {
		fmt.Printf("Error writing history file: %v\n", err)
		return err
	}

	return nil
}

// GenerateImage 生成图片
func (a *App) GenerateImage(paramsJSON string) (string, error) {
	var params map[string]interface{}
	if err := json.Unmarshal([]byte(paramsJSON), &params); err != nil {
		return "", err
	}

	// 处理参考图（支持多图）
	var refImages []string
	if refImagesRaw, ok := params["referenceImages"].([]interface{}); ok {
		for _, img := range refImagesRaw {
			if imgStr, ok := img.(string); ok && imgStr != "" {
				refImages = append(refImages, imgStr)
			}
		}
	}

	// 检查是否配置了 API
	if a.apiConfig.APIKey == "" {
		return "", fmt.Errorf("请先在左侧配置 API Key")
	}

	// 使用真实 API
	outputPath, taskID, rawBody, err := a.callRealAPI(params["prompt"].(string), refImages, params)
	if err != nil {
		// API 调用失败，返回错误
		return "", fmt.Errorf("API 调用失败: %v", err)
	}

	// 使用 API 返回的 taskID 作为记录 ID，如果没有则用时间戳
	recordID := taskID
	if recordID == "" {
		recordID = fmt.Sprintf("%d", time.Now().UnixMilli())
	}

	// 构建返回数据
	result := HistoryItem{
		ID:              recordID,
		Timestamp:       time.Now().Format(time.RFC3339),
		Prompt:          params["prompt"].(string),
		Model:           params["model"].(string),
		ReferenceImages: refImages,
		OutputImages:    []string{outputPath},
		Status:          "completed",
		RawResponse:     rawBody,
	}

	if ar, ok := params["aspectRatio"].(string); ok {
		result.AspectRatio = ar
	}
	if res, ok := params["resolution"].(string); ok {
		result.Resolution = res
	}

	data, err := json.Marshal(result)
	if err != nil {
		return "", err
	}

	// 自动存入历史记录文件
	a.SaveHistory(string(data))

	return string(data), nil
}

// callRealAPI 调用真实的 apimart.ai API
func (a *App) callRealAPI(prompt string, refImages []string, params map[string]interface{}) (string, string, string, error) {
	url := a.apiConfig.APIEndpoint
	if url == "" {
		url = "https://api.apimart.ai/v1/images/generations"
	}

	// 映射分辨率
	resolution := "1K"
	if res, ok := params["resolution"].(string); ok {
		switch res {
		case "1K", "1024":
			resolution = "1K"
		case "2K", "2048":
			resolution = "2K"
		case "4K", "4096":
			resolution = "4K"
		default:
			resolution = res // 默认透传，如果前端传了 1K/2K/4K 以外的
		}
	}

	// 映射模型
	model := a.apiConfig.Model
	if m, ok := params["model"].(string); ok && m != "" {
		model = m
	}

	// 映射尺寸比例
	size := "1:1"
	if ar, ok := params["aspectRatio"].(string); ok {
		size = ar
	}

	// 构建 Payload
	payload := map[string]interface{}{
		"model":      model,
		"prompt":     prompt,
		"size":       size,
		"n":          1,
		"resolution": resolution,
	}

	// 如果有参考图
	if len(refImages) > 0 {
		var imageURLs []string
		for _, path := range refImages {
			// 如果是本地路径，读取并转换为 base64
			if _, err := os.Stat(path); err == nil {
				data, err := ioutil.ReadFile(path)
				if err == nil {
					mimeType := http.DetectContentType(data)
					base64Data := base64.StdEncoding.EncodeToString(data)
					imageURLs = append(imageURLs, fmt.Sprintf("data:%s;base64,%s", mimeType, base64Data))
				}
			} else if strings.HasPrefix(path, "http") {
				imageURLs = append(imageURLs, path)
			}
		}
		if len(imageURLs) > 0 {
			payload["image_urls"] = imageURLs
		}
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", "", "", err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", "", "", err
	}

	req.Header.Set("Authorization", "Bearer "+a.apiConfig.APIKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: time.Duration(a.apiConfig.Timeout) * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		if resp.StatusCode == http.StatusPaymentRequired {
			return "", "", "", fmt.Errorf("API 额度已用尽，请检查您的令牌状态")
		}
		return "", "", "", fmt.Errorf("API 错误 (状态码 %d): %s", resp.StatusCode, string(body))
	}

	// 解析响应
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", "", "", err
	}

	var apiResponse struct {
		Code int `json:"code"`
		Data []struct {
			URL    string `json:"url"`
			B64    string `json:"b64_json"`
			Status string `json:"status"`
			TaskID string `json:"task_id"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &apiResponse); err != nil {
		return "", "", "", fmt.Errorf("解析响应失败: %v, 原始数据: %s", err, string(body))
	}

	if len(apiResponse.Data) == 0 {
		return "", "", string(body), fmt.Errorf("API 未返回任何数据, 原始数据: %s", string(body))
	}

	// 如果直接返回了图片数据
	if apiResponse.Data[0].B64 != "" {
		path, err := a.saveBase64Image(apiResponse.Data[0].B64)
		return path, apiResponse.Data[0].TaskID, string(body), err
	}
	if apiResponse.Data[0].URL != "" && apiResponse.Data[0].TaskID == "" {
		path, err := a.downloadAndSaveImage(apiResponse.Data[0].URL)
		return path, "", string(body), err
	}

	// 如果返回了任务 ID，进行轮询
	taskID := apiResponse.Data[0].TaskID
	if taskID == "" {
		return "", "", "", fmt.Errorf("API 响应中没有图片数据或任务 ID, 原始数据: %s", string(body))
	}

	path, retTaskID, rawBody, err := a.pollTaskResult(taskID)
	return path, retTaskID, rawBody, err
}

// pollTaskResult 轮询任务结果
func (a *App) pollTaskResult(taskID string) (string, string, string, error) {
	url := fmt.Sprintf("https://api.apimart.ai/v1/tasks/%s", taskID)
	maxRetries := 30 // 最多轮询 60 秒
	interval := 2 * time.Second

	for i := 0; i < maxRetries; i++ {
		time.Sleep(interval)

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return "", "", "", err
		}

		req.Header.Set("Authorization", "Bearer "+a.apiConfig.APIKey)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			continue
		}

		body, err := ioutil.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			continue
		}

		// 使用 map 动态解析，因为 Data 可能是数组也可能是对象
		var fullResponse map[string]interface{}
		if err := json.Unmarshal(body, &fullResponse); err != nil {
			continue
		}

		data, ok := fullResponse["data"]
		if !ok {
			continue
		}

		var status string
		var finalData map[string]interface{}

		// 处理 Data 是对象的情况 (Polling)
		if obj, isObj := data.(map[string]interface{}); isObj {
			status, _ = obj["status"].(string)
			finalData = obj
		} else if arr, isArr := data.([]interface{}); isArr && len(arr) > 0 {
			// 处理 Data 是数组的情况 (Initial)
			if first, ok := arr[0].(map[string]interface{}); ok {
				status, _ = first["status"].(string)
				finalData = first
			}
		}

		if status == "succeeded" || status == "finished" || status == "completed" {
			// 获取图片地址。APIMart 的格式比较深: data.result.images[0].url[0]
			var imgURL string
			if result, ok := finalData["result"].(map[string]interface{}); ok {
				if images, ok := result["images"].([]interface{}); ok && len(images) > 0 {
					if firstImg, ok := images[0].(map[string]interface{}); ok {
						if urls, ok := firstImg["url"].([]interface{}); ok && len(urls) > 0 {
							imgURL, _ = urls[0].(string)
						} else if u, ok := firstImg["url"].(string); ok {
							imgURL = u
						}
					}
				}
			}

			// 如果没找到，尝试直接在 finalData 找 (兼容性)
			if imgURL == "" {
				imgURL, _ = finalData["url"].(string)
			}

			if imgURL != "" {
				path, err := a.downloadAndSaveImage(imgURL)
				return path, taskID, string(body), err
			}

			// 检查 Base64
			if b64, ok := finalData["b64_json"].(string); ok && b64 != "" {
				path, err := a.saveBase64Image(b64)
				return path, taskID, string(body), err
			}

			return "", "", "", fmt.Errorf("任务已完成但未找到图片链接, 原始数据: %s", string(body))
		}

		if status == "failed" || status == "error" {
			return "", "", "", fmt.Errorf("任务执行失败, 原始数据: %s", string(body))
		}
	}

	return "", "", "", fmt.Errorf("等待任务完成超时 (Task ID: %s)", taskID)
}

// saveBase64Image 保存 Base64 图片
func (a *App) saveBase64Image(base64Data string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		return "", err
	}

	filename := fmt.Sprintf("output_%d.jpg", time.Now().UnixMilli())
	filePath := filepath.Join(a.dataDir, "outputs", filename)

	if err := ioutil.WriteFile(filePath, data, 0644); err != nil {
		return "", err
	}

	return filePath, nil
}

// downloadAndSaveImage 下载并保存图片
func (a *App) downloadAndSaveImage(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载图片失败 (状态码 %d)", resp.StatusCode)
	}

	filename := fmt.Sprintf("output_%d.jpg", time.Now().UnixMilli())
	filePath := filepath.Join(a.dataDir, "outputs", filename)

	out, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return "", err
	}

	return filePath, nil
}

// SaveImage 弹出对话框保存图片
func (a *App) SaveImage(path string) error {
	fmt.Printf("Core: Backend SaveImage called for path: %s\n", path)

	// 检查源文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		fmt.Printf("Core: Source file NOT found: %s\n", path)
		return fmt.Errorf("源文件不存在: %s", path)
	}

	// 获取文件名
	filename := filepath.Base(path)

	// 弹出保存对话框
	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: filename,
		Title:           "保存图片",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "图片文件 (*.jpg;*.png)",
				Pattern:     "*.jpg;*.png",
			},
		},
	})

	if err != nil {
		fmt.Printf("Core: SaveFileDialog error: %v\n", err)
		return err
	}

	if savePath == "" {
		fmt.Println("Core: User cancelled save dialog")
		return nil // 用户取消了
	}

	fmt.Printf("Core: User selected save path: %s\n", savePath)

	// 复制文件
	err = copyFile(path, savePath)
	if err != nil {
		fmt.Printf("Core: copyFile failed: %v\n", err)
		return err
	}

	fmt.Printf("Core: File successfully copied to: %s\n", savePath)
	return nil
}

// OpenFolder 打开包含文件夹
func (a *App) OpenFolder(path string) error {
	// 如果传入的是具体文件，打开其父目录并选中文件（如果支持）
	// 在 Mac 上通常使用 open -R
	fmt.Printf("Core: Opening folder for path: %s\n", path)

	// 如果是文件夹直接打开，如果是文件打开父目录
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	if info.IsDir() {
		runtime.BrowserOpenURL(a.ctx, path)
		return nil
	}

	// 在 macOS 上，我们可以使用特定的命令来在 Finder 中显示并选中文件
	// 但 runtime 库没有直接支持 show in finder
	// 我们可以尝试打开父目录
	parent := filepath.Dir(path)
	runtime.BrowserOpenURL(a.ctx, parent)
	return nil
}

// OpenImage 在默认系统查看器中打开图片
func (a *App) OpenImage(path string) error {
	fmt.Printf("Core: Opening image in system viewer: %s\n", path)
	runtime.BrowserOpenURL(a.ctx, path)
	return nil
}

// copyFile 复制文件
func copyFile(src, dst string) error {
	fmt.Printf("Core: Copying file from %s to %s\n", src, dst)
	sourceFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("无法打开源文件: %v", err)
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("无法创建目标文件: %v", err)
	}
	defer destFile.Close()

	n, err := io.Copy(destFile, sourceFile)
	if err != nil {
		return fmt.Errorf("复制过程出错: %v", err)
	}

	fmt.Printf("Core: Copied %d bytes\n", n)
	return nil
}
