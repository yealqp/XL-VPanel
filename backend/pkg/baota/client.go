package baota

import (
	"bytes"
	"crypto/md5"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	BaseURL string
	APIKey  string
	client  *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
	// 创建跳过SSL验证的HTTP客户端
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}

	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
		client: &http.Client{
			Timeout:   30 * time.Second,
			Transport: tr,
		},
	}
}

type CreateSiteRequest struct {
	AddDNSRecord *bool   `json:"add_dns_record,omitempty"`
	Codeing      string  `json:"codeing"`
	Datapassword *string `json:"datapassword,omitempty"`
	Datauser     *string `json:"datauser,omitempty"`
	FTP          *bool   `json:"ftp,omitempty"`
	FTPPassword  *string `json:"ftp_password,omitempty"`
	FTPUsername  *string `json:"ftp_username,omitempty"`
	Need404      *string `json:"need_404,omitempty"`
	NeedIndex    *string `json:"need_index,omitempty"`
	Path         string  `json:"path"`
	Port         string  `json:"port"`
	PS           string  `json:"ps"`
	RequestTime  *string `json:"request_time,omitempty"`
	RequestToken *string `json:"request_token,omitempty"`
	SQL          string  `json:"sql"`
	Type         string  `json:"type"`
	TypeID       string  `json:"type_id"`
	Version      string  `json:"version"`
	Webname      string  `json:"webname"`
}

type CreateSiteResponse struct {
	DatabaseName   *string  `json:"databaseName,omitempty"`
	DatabasePass   *string  `json:"databasePass,omitempty"`
	DatabaseStatus *bool    `json:"databaseStatus,omitempty"`
	DatabaseUser   *string  `json:"databaseUser,omitempty"`
	FTPPass        *string  `json:"ftpPass,omitempty"`
	FTPStatus      *bool    `json:"ftpStatus,omitempty"`
	FTPUser        *string  `json:"ftpUser,omitempty"`
	GitStatus      *bool    `json:"gitStatus,omitempty"`
	SiteID         *float64 `json:"siteId,omitempty"`
	SiteStatus     *bool    `json:"siteStatus,omitempty"`
}

type AddDomainRequest struct {
	Domain  string `json:"domain"`
	Webname string `json:"webname"`
	ID      int    `json:"id"`
}

type AddDomainResponse struct {
	Domains []struct {
		Name   string `json:"name"`
		Status bool   `json:"status"`
		Msg    string `json:"msg"`
	} `json:"domains"`
}

type DeleteDomainRequest struct {
	Domain  string `json:"domain"`
	Webname string `json:"webname"`
	ID      int    `json:"id"`
	Port    string `json:"port"`
}

type DeleteDomainResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

type GetDomainListRequest struct {
	Table  string `json:"table"`
	List   string `json:"list"`
	Search string `json:"search"`
}

type DomainListItem struct {
	ID      int    `json:"id"`
	PID     int    `json:"pid"`
	Name    string `json:"name"`
	Port    int    `json:"port"`
	AddTime string `json:"addtime"`
	CNName  string `json:"cn_name"`
}

type SiteSizeInfo struct {
	Size float64 `json:"size"` // 站点大小，单位字节
}

type DatabaseSizeInfo struct {
	DataSize string `json:"data_size"` // 数据库大小，如"123.45MB"
}

type GetDirectoryRequest struct {
	Path        string `json:"path"`
	Page        int    `json:"p"`
	ShowRow     int    `json:"showRow"`
	Search      string `json:"search"`
	IsOperating string `json:"is_operating"`
}

type FileItem struct {
	Name     string `json:"nm"`   // 文件名
	Size     int64  `json:"sz"`   // 文件大小
	MTime    int64  `json:"mt"`   // 修改时间
	Access   string `json:"acc"`  // 权限
	User     string `json:"user"` // 所有者
	Link     string `json:"lnk"`  // 链接
	DownURL  string `json:"durl"` // 下载URL
	Compress int    `json:"cmp"`  // 压缩状态
	Favorite string `json:"fav"`  // 收藏状态
	Remark   string `json:"rmk"`  // 备注
	Top      int    `json:"top"`  // 置顶状态
	SortName string `json:"sn"`   // 排序名称
}

type DirectoryItem struct {
	Name     string `json:"nm"`   // 目录名
	Size     int64  `json:"sz"`   // 目录大小
	MTime    int64  `json:"mt"`   // 修改时间
	Access   string `json:"acc"`  // 权限
	User     string `json:"user"` // 所有者
	Link     string `json:"lnk"`  // 链接
	DownURL  string `json:"durl"` // 下载URL
	Compress int    `json:"cmp"`  // 压缩状态
	Favorite string `json:"fav"`  // 收藏状态
	Remark   string `json:"rmk"`  // 备注
	Top      int    `json:"top"`  // 置顶状态
	SortName string `json:"sn"`   // 排序名称
}

type GetDirectoryResponse struct {
	Store       []interface{}   `json:"store"`
	FileRecycle bool            `json:"file_recycle"`
	Page        string          `json:"page"`
	Path        string          `json:"path"`
	Dir         []DirectoryItem `json:"dir"`
	Files       []FileItem      `json:"files"`
}

type GetFileContentRequest struct {
	Path string `json:"path"`
}

type GetFileContentResponse struct {
	Status   bool     `json:"status"`
	OnlyRead bool     `json:"only_read"`
	Size     int64    `json:"size"`
	Encoding string   `json:"encoding"`
	Data     string   `json:"data"`
	Historys []string `json:"historys"`
	AutoSave *string  `json:"auto_save"`
	StMtime  string   `json:"st_mtime"`
}

type SaveFileRequest struct {
	Path     string `json:"path"`
	Data     string `json:"data"`
	Encoding string `json:"encoding"`
	StMtime  string `json:"st_mtime"`
	Force    string `json:"force"`
}

type SaveFileResponse struct {
	Status   bool     `json:"status"`
	Msg      string   `json:"msg"`
	Historys []string `json:"historys"`
	StMtime  string   `json:"st_mtime"`
}

type CreateFileRequest struct {
	Path string `json:"path"`
}

type CreateFileResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

type CreateFolderRequest struct {
	Path string `json:"path"`
}

type CreateFolderResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

type DeleteFileRequest struct {
	Path string `json:"path"`
}

type DeleteFileResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

type RenameFileRequest struct {
	OldName string `json:"sfile"`
	NewName string `json:"dfile"`
	Rename  string `json:"rename"`
}

type RenameFileResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

type CopyFileRequest struct {
	SourcePath string `json:"sfile"`
	TargetPath string `json:"dfile"`
}

type CopyFileResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

type MoveFileRequest struct {
	SourcePath string `json:"sfile"`
	TargetPath string `json:"dfile"`
}

type MoveFileResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

func (c *Client) CreateSite(req *CreateSiteRequest) (*CreateSiteResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 设置签名信息
	timeStr := strconv.FormatInt(nowTime, 10)
	req.RequestTime = &timeStr
	req.RequestToken = &requestToken

	// 准备请求数据
	data := url.Values{}
	data.Set("webname", req.Webname)
	data.Set("path", req.Path)
	data.Set("type", req.Type)
	data.Set("version", req.Version)
	data.Set("port", req.Port)
	data.Set("ps", req.PS)
	data.Set("sql", req.SQL)
	data.Set("codeing", req.Codeing)
	data.Set("type_id", req.TypeID)
	data.Set("request_time", timeStr)
	data.Set("request_token", requestToken)

	// 添加可选参数
	if req.AddDNSRecord != nil {
		data.Set("add_dns_record", fmt.Sprintf("%t", *req.AddDNSRecord))
	}
	if req.Datauser != nil {
		data.Set("datauser", *req.Datauser)
	}
	if req.Datapassword != nil {
		data.Set("datapassword", *req.Datapassword)
	}
	if req.FTP != nil {
		data.Set("ftp", fmt.Sprintf("%t", *req.FTP))
	}
	if req.FTPUsername != nil {
		data.Set("ftp_username", *req.FTPUsername)
	}
	if req.FTPPassword != nil {
		data.Set("ftp_password", *req.FTPPassword)
	}
	if req.Need404 != nil {
		data.Set("need_404", *req.Need404)
	}
	if req.NeedIndex != nil {
		data.Set("need_index", *req.NeedIndex)
	}

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/site?action=AddSite"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response CreateSiteResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

func (c *Client) TestConnection() error {
	// 简单的连接测试
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	data := url.Values{}
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/system?action=GetSystemTotal"

	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("connection test failed with status: %d", resp.StatusCode)
	}

	return nil
}

// 添加域名
func (c *Client) AddDomain(req *AddDomainRequest) (*AddDomainResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 准备请求数据
	data := url.Values{}
	data.Set("domain", req.Domain)
	data.Set("webname", req.Webname)
	data.Set("id", strconv.Itoa(req.ID))
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/site?action=AddDomain"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 尝试解析为标准响应格式 {"domains": [...]}
	var response AddDomainResponse
	if err := json.Unmarshal(body, &response); err != nil {
		// 如果解析标准格式失败，尝试解析为错误响应格式 {"status": false, "msg": "错误信息"}
		var errorResp struct {
			Status bool   `json:"status"`
			Msg    string `json:"msg"`
		}
		if errParseError := json.Unmarshal(body, &errorResp); errParseError == nil {
			// 如果成功解析为错误响应格式，且status为false，则返回错误
			if !errorResp.Status {
				return nil, fmt.Errorf("baota API error: %s", errorResp.Msg)
			}
		}
		return nil, fmt.Errorf("failed to parse response: %w, body: %s", err, string(body))
	}

	return &response, nil
}

// 删除域名
func (c *Client) DeleteDomain(req *DeleteDomainRequest) (*DeleteDomainResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 准备请求数据
	data := url.Values{}
	data.Set("domain", req.Domain)
	data.Set("webname", req.Webname)
	data.Set("id", strconv.Itoa(req.ID))
	data.Set("port", req.Port)
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/site?action=DelDomain"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response DeleteDomainResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 获取域名列表
func (c *Client) GetDomainList(siteID int) ([]DomainListItem, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 准备请求数据
	data := url.Values{}
	data.Set("table", "domain")
	data.Set("list", "True")
	data.Set("search", strconv.Itoa(siteID))
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/data?action=getData"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var domains []DomainListItem
	if err := json.Unmarshal(body, &domains); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return domains, nil
}

// 获取站点空间用量
func (c *Client) GetSiteSize(sitePath string) (*SiteSizeInfo, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 准备请求数据
	data := url.Values{}
	data.Set("path", sitePath)
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/files?action=get_path_size"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var sizeInfo SiteSizeInfo
	if err := json.Unmarshal(body, &sizeInfo); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &sizeInfo, nil
}

// 获取数据库大小
func (c *Client) GetDatabaseSize(databaseName string) (*DatabaseSizeInfo, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 准备请求数据
	data := url.Values{}
	data.Set("db_name", databaseName)
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/database?action=GetInfo"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var dbSizeInfo DatabaseSizeInfo
	if err := json.Unmarshal(body, &dbSizeInfo); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &dbSizeInfo, nil
}

// 解析数据库大小字符串，返回MB单位的大小
func ParseDatabaseSize(sizeStr string) float64 {
	if sizeStr == "" {
		return 0
	}

	// 转换为小写便于处理
	sizeStr = strings.ToLower(sizeStr)

	// 提取数字部分
	var numStr string
	var unit string

	if strings.HasSuffix(sizeStr, "kb") {
		numStr = strings.TrimSuffix(sizeStr, "kb")
		unit = "kb"
	} else if strings.HasSuffix(sizeStr, "mb") {
		numStr = strings.TrimSuffix(sizeStr, "mb")
		unit = "mb"
	} else if strings.HasSuffix(sizeStr, "gb") {
		numStr = strings.TrimSuffix(sizeStr, "gb")
		unit = "gb"
	} else if strings.HasSuffix(sizeStr, "b") {
		numStr = strings.TrimSuffix(sizeStr, "b")
		unit = "b"
	} else {
		// 如果没有单位，假设是字节
		numStr = sizeStr
		unit = "b"
	}

	// 解析数字
	size, err := strconv.ParseFloat(strings.TrimSpace(numStr), 64)
	if err != nil {
		return 0
	}

	// 转换为MB并保留4位小数
	var result float64
	switch unit {
	case "b":
		result = size / (1024 * 1024)
	case "kb":
		result = size / 1024
	case "mb":
		result = size
	case "gb":
		result = size * 1024
	default:
		return 0
	}

	// 保留4位小数
	return math.Round(result*10000) / 10000
}

// 获取目录文件列表
func (c *Client) GetDirectory(req *GetDirectoryRequest) (*GetDirectoryResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 准备请求数据
	data := url.Values{}
	data.Set("path", req.Path)
	data.Set("p", strconv.Itoa(req.Page))
	data.Set("showRow", strconv.Itoa(req.ShowRow))
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	// 构建请求URL - 使用正确的端点
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/files?action=GetDirNew"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response GetDirectoryResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w, body: %s", err, string(body))
	}

	return &response, nil
}

// 获取文件内容
func (c *Client) GetFileContent(req *GetFileContentRequest) (*GetFileContentResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 准备请求数据
	data := url.Values{}
	data.Set("path", req.Path)
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/files?action=GetFileBody"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response GetFileContentResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 保存文件内容
func (c *Client) SaveFile(req *SaveFileRequest) (*SaveFileResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 准备请求数据
	data := url.Values{}
	data.Set("path", req.Path)
	data.Set("data", req.Data)
	data.Set("encoding", req.Encoding)
	data.Set("st_mtime", req.StMtime)
	data.Set("force", req.Force)
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/files?action=SaveFileBody"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response SaveFileResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 创建文件
func (c *Client) CreateFile(req *CreateFileRequest) (*CreateFileResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 准备请求数据
	data := url.Values{}
	data.Set("path", req.Path)
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/files?action=CreateFile"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response CreateFileResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 创建文件夹
func (c *Client) CreateFolder(req *CreateFolderRequest) (*CreateFolderResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 准备请求数据
	data := url.Values{}
	data.Set("path", req.Path)
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/files?action=CreateDir"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response CreateFolderResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 删除文件
func (c *Client) DeleteFile(req *DeleteFileRequest) (*DeleteFileResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 准备请求数据
	data := url.Values{}
	data.Set("path", req.Path)
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/files?action=DeleteFile"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response DeleteFileResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 重命名文件
func (c *Client) RenameFile(req *RenameFileRequest) (*RenameFileResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 准备请求数据
	data := url.Values{}
	data.Set("sfile", req.OldName)
	data.Set("dfile", req.NewName)
	data.Set("rename", req.Rename)
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/files?action=MvFile"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response RenameFileResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 复制文件
func (c *Client) CopyFile(req *CopyFileRequest) (*CopyFileResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 准备请求数据
	data := url.Values{}
	data.Set("sfile", req.SourcePath)
	data.Set("dfile", req.TargetPath)
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/files?action=CopyFile"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response CopyFileResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 移动文件
func (c *Client) MoveFile(req *MoveFileRequest) (*MoveFileResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 准备请求数据
	data := url.Values{}
	data.Set("sfile", req.SourcePath)
	data.Set("dfile", req.TargetPath)
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/files?action=MvFile"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response MoveFileResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 文件上传相关结构体
type UploadFileRequest struct {
	Path     string `json:"path"`
	Encoding string `json:"encoding"`
}

type UploadFileResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

type CheckUploadFileRequest struct {
	Filename string `json:"filename"`
}

type CheckUploadFileResponse struct {
	Status bool `json:"status"`
	Msg    struct {
		Size int64 `json:"size"`
	} `json:"msg"`
}

type ChunkUploadRequest struct {
	Path  string `json:"f_path"`
	Name  string `json:"f_name"`
	Size  int64  `json:"f_size"`
	Start int64  `json:"f_start"`
}

type ChunkUploadResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

// 检查文件是否存在（断点续传）
func (c *Client) CheckUploadFile(req *CheckUploadFileRequest) (*CheckUploadFileResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 准备请求数据
	data := url.Values{}
	data.Set("filename", req.Filename)
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/files?action=upload_file_exists"

	// 发送请求
	resp, err := c.client.PostForm(requestURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response CheckUploadFileResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 分片上传文件
func (c *Client) ChunkUploadFile(req *ChunkUploadRequest, fileData []byte) (interface{}, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 创建multipart form
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// 添加表单字段
	writer.WriteField("f_path", req.Path)
	writer.WriteField("f_name", req.Name)
	writer.WriteField("f_size", strconv.FormatInt(req.Size, 10))
	writer.WriteField("f_start", strconv.FormatInt(req.Start, 10))
	writer.WriteField("request_time", strconv.FormatInt(nowTime, 10))
	writer.WriteField("request_token", requestToken)

	// 添加文件数据
	part, err := writer.CreateFormFile("blob", req.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}
	part.Write(fileData)

	writer.Close()

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/files?action=upload"

	// 创建请求
	req2, err := http.NewRequest("POST", requestURL, &buf)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req2.Header.Set("Content-Type", writer.FormDataContentType())

	// 发送请求
	resp, err := c.client.Do(req2)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 尝试解析为数字（返回下一个分片的起始位置）
	if size, err := strconv.ParseInt(string(body), 10, 64); err == nil {
		return size, nil
	}

	// 解析为JSON响应
	var response ChunkUploadResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// SSL证书验证请求
type VerifyCertificateRequest struct {
	Key  string `json:"key"`
	Cert string `json:"cert"`
}

// SSL证书验证响应
type VerifyCertificateResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

// 设置SSL证书请求
type SetSSLRequest struct {
	Type     int    `json:"type"`
	SiteName string `json:"siteName"`
	Key      string `json:"key"`
	Csr      string `json:"csr"`
}

// 设置SSL证书响应
type SetSSLResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

// 获取SSL证书请求
type GetSSLRequest struct {
	SiteName string `json:"siteName"`
}

// SSL证书数据
type SSLCertData struct {
	Issuer    string   `json:"issuer"`
	IssuerO   string   `json:"issuer_O"`
	NotAfter  string   `json:"notAfter"`
	NotBefore string   `json:"notBefore"`
	DNS       []string `json:"dns"`
	Subject   string   `json:"subject"`
	Endtime   int      `json:"endtime"`
	ID        int      `json:"id"`
	PS        string   `json:"ps"`
}

// TLS版本配置
type TLSVersions struct {
	TLSv1  bool `json:"TLSv1"`
	TLSv11 bool `json:"TLSv1.1"`
	TLSv12 bool `json:"TLSv1.2"`
	TLSv13 bool `json:"TLSv1.3"`
}

// 推送配置
type PushConfig struct {
	Status bool `json:"status"`
}

// 域名信息
type DomainInfo struct {
	Name string `json:"name"`
}

// 获取SSL证书响应
type GetSSLResponse struct {
	Status      bool         `json:"status"`
	OID         int          `json:"oid"`
	Domain      []DomainInfo `json:"domain"`
	Key         string       `json:"key"`
	Csr         string       `json:"csr"`
	Type        int          `json:"type"`
	HttpTohttps bool         `json:"httpTohttps"`
	CertData    SSLCertData  `json:"cert_data"`
	Email       string       `json:"email"`
	Index       string       `json:"index"`
	AuthType    string       `json:"auth_type"`
	TLSVersions TLSVersions  `json:"tls_versions"`
	Push        PushConfig   `json:"push"`
	HttpsMode   bool         `json:"https_mode"`
}

// 获取运行目录请求
type GetRunPathRequest struct {
	ID   int    `json:"id"`
	Path string `json:"path"`
}

// 运行目录信息
type RunPathInfo struct {
	RunPath string   `json:"runPath"`
	Dirs    []string `json:"dirs"`
}

// 获取运行目录响应
type GetRunPathResponse struct {
	SyncGit bool        `json:"sync_git"`
	Logs    bool        `json:"logs"`
	Userini bool        `json:"userini"`
	RunPath RunPathInfo `json:"runPath"`
	Pass    bool        `json:"pass"`
}

// 设置运行目录请求
type SetRunPathRequest struct {
	ID      int    `json:"id"`
	RunPath string `json:"runPath"`
}

// 设置运行目录响应
type SetRunPathResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

// 获取默认文档请求
type GetIndexRequest struct {
	ID int `json:"id"`
}

// 设置默认文档请求
type SetIndexRequest struct {
	ID    int    `json:"id"`
	Index string `json:"Index"`
}

// 设置默认文档响应
type SetIndexResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

// 简单文件上传（小文件）
func (c *Client) UploadFile(req *UploadFileRequest, fileData []byte, fileName string) (*UploadFileResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 创建multipart form
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// 添加表单字段
	writer.WriteField("request_time", strconv.FormatInt(nowTime, 10))
	writer.WriteField("request_token", requestToken)

	// 添加文件数据
	part, err := writer.CreateFormFile("zunfile", fileName)
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}
	part.Write(fileData)

	writer.Close()

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := fmt.Sprintf("%s/files?action=UploadFile&path=%s&encoding=%s",
		baseURL, url.QueryEscape(req.Path), req.Encoding)

	// 创建请求
	req2, err := http.NewRequest("POST", requestURL, &buf)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req2.Header.Set("Content-Type", writer.FormDataContentType())

	// 发送请求
	resp, err := c.client.Do(req2)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response UploadFileResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 获取运行目录
func (c *Client) GetRunPath(req *GetRunPathRequest) (*GetRunPathResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 构建请求数据
	data := url.Values{}
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)
	data.Set("id", strconv.Itoa(req.ID))
	data.Set("path", req.Path)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/site?action=GetDirUserINI"

	// 创建请求
	httpReq, err := http.NewRequest("POST", requestURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 发送请求
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response GetRunPathResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 设置运行目录
func (c *Client) SetRunPath(req *SetRunPathRequest) (*SetRunPathResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 构建请求数据
	data := url.Values{}
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)
	data.Set("id", strconv.Itoa(req.ID))
	data.Set("runPath", req.RunPath)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/site?action=SetSiteRunPath"

	// 创建请求
	httpReq, err := http.NewRequest("POST", requestURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 发送请求
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response SetRunPathResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 获取默认文档
func (c *Client) GetIndex(req *GetIndexRequest) (string, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 构建请求数据
	data := url.Values{}
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)
	data.Set("id", strconv.Itoa(req.ID))

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/site?action=GetIndex"

	// 创建请求
	httpReq, err := http.NewRequest("POST", requestURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 发送请求
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	// 响应是直接的字符串，不是JSON
	return string(body), nil
}

// 设置默认文档
func (c *Client) SetIndex(req *SetIndexRequest) (*SetIndexResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 构建请求数据
	data := url.Values{}
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)
	data.Set("id", strconv.Itoa(req.ID))
	data.Set("Index", req.Index)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/site?action=SetIndex"

	// 创建请求
	httpReq, err := http.NewRequest("POST", requestURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 发送请求
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response SetIndexResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 验证SSL证书
func (c *Client) VerifyCertificate(req *VerifyCertificateRequest) (*VerifyCertificateResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 构建请求数据
	data := url.Values{}
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)
	data.Set("key", req.Key)
	data.Set("cert", req.Cert)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/ssl/cert/verify_certificate_chain"

	// 创建请求
	httpReq, err := http.NewRequest("POST", requestURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 发送请求
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response VerifyCertificateResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 设置SSL证书
func (c *Client) SetSSL(req *SetSSLRequest) (*SetSSLResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 构建请求数据
	data := url.Values{}
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)
	data.Set("type", strconv.Itoa(req.Type))
	data.Set("siteName", req.SiteName)
	data.Set("key", req.Key)
	data.Set("csr", req.Csr)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/site?action=SetSSL"

	// 创建请求
	httpReq, err := http.NewRequest("POST", requestURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 发送请求
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response SetSSLResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 获取SSL证书
func (c *Client) GetSSL(req *GetSSLRequest) (*GetSSLResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 构建请求数据
	data := url.Values{}
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)
	data.Set("siteName", req.SiteName)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/site?action=GetSSL"

	// 创建请求
	httpReq, err := http.NewRequest("POST", requestURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 发送请求
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response GetSSLResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 强制HTTPS请求
type HttpToHttpsRequest struct {
	SiteName string `json:"siteName"`
}

// 强制HTTPS响应
type HttpToHttpsResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

// 关闭强制HTTPS请求
type CloseToHttpsRequest struct {
	SiteName string `json:"siteName"`
}

// 关闭强制HTTPS响应
type CloseToHttpsResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

// 开启强制HTTPS
func (c *Client) HttpToHttps(req *HttpToHttpsRequest) (*HttpToHttpsResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 构建请求数据
	data := url.Values{}
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)
	data.Set("siteName", req.SiteName)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/site?action=HttpToHttps"

	// 创建请求
	httpReq, err := http.NewRequest("POST", requestURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 发送请求
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response HttpToHttpsResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// 关闭强制HTTPS
func (c *Client) CloseToHttps(req *CloseToHttpsRequest) (*CloseToHttpsResponse, error) {
	// 生成签名
	nowTime := time.Now().Unix()
	keyMd5 := fmt.Sprintf("%x", md5.Sum([]byte(c.APIKey)))
	tokenString := strconv.FormatInt(nowTime, 10) + keyMd5
	requestToken := fmt.Sprintf("%x", md5.Sum([]byte(tokenString)))

	// 构建请求数据
	data := url.Values{}
	data.Set("request_time", strconv.FormatInt(nowTime, 10))
	data.Set("request_token", requestToken)
	data.Set("siteName", req.SiteName)

	// 构建请求URL
	baseURL := c.BaseURL
	if baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	requestURL := baseURL + "/site?action=CloseToHttps"

	// 创建请求
	httpReq, err := http.NewRequest("POST", requestURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 发送请求
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var response CloseToHttpsResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}
