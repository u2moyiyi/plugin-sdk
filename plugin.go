package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/hashicorp/go-plugin"
	"google.golang.org/grpc"

	pluginproto "github.com/u2moyiyi/plugin-sdk/proto"
)

// Plugin 插件接口，所有插件必须实现此接口
type Plugin interface {
	// GetInfo 返回插件信息
	GetInfo(ctx context.Context) *PluginInfo
	// HandleRequest 处理 HTTP 请求
	HandleRequest(ctx context.Context, req *Request) *Response
	// Shutdown 插件关闭时的清理工作
	Shutdown(ctx context.Context) error
}

// Request HTTP 请求
type Request struct {
	Method   string
	Path     string
	Headers  map[string]string
	Query    map[string]string
	Body     []byte
	UserId   string
	Username string
	Roles    []string
}

// Response HTTP 响应
type Response struct {
	StatusCode int
	Headers    map[string]string
	Body       []byte
}

// PluginInfo 插件信息（SDK 公共类型）
type PluginInfo struct {
	ID          string
	Name        string
	Version     string
	Description string
	DBTables    []string
	Routes      []RouteInfo
	Menus       []MenuInfo
	Frontend    *FrontendInfo
}

// RouteInfo 路由信息（SDK 公共类型）
type RouteInfo struct {
	Path      string
	Name      string
	Method    string
	Summary   string
	Title     string // 前端用
	Component string // 前端用
	Icon      string
	Hidden    bool
}

// MenuInfo 菜单信息（SDK 公共类型）
type MenuInfo struct {
	Name     string
	Icon     string
	Path     string
	Order    int
	Hidden   bool
	Children []MenuInfo
}

// FrontendInfo 前端信息（SDK 公共类型）
type FrontendInfo struct {
	Enabled bool
	Version string
	Routes  []RouteInfo
}

// DBProxy 数据库代理接口
type DBProxy interface {
	Exec(ctx context.Context, sql, table string, args ...interface{}) (rowsAffected, lastInsertId int64, err error)
	Query(ctx context.Context, sql, table string, args ...interface{}) ([]map[string]string, error)
	QueryOne(ctx context.Context, sql, table string, args ...interface{}) (map[string]string, error)
	Insert(ctx context.Context, table string, data map[string]interface{}) (int64, error)
	Update(ctx context.Context, sql, table string, args ...interface{}) (int64, error)
	Delete(ctx context.Context, sql, table string, args ...interface{}) (int64, error)
}

// CacheProxy 缓存代理接口
type CacheProxy interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string, ttlSec int64) error
}

// BasePlugin 基础插件实现，提供默认方法
type BasePlugin struct {
	info    *PluginManifest
	dbProxy DBProxy
	cache   CacheProxy
	hostCli pluginproto.HostServiceClient
	pluginID string
}

// DB 获取数据库代理
func (p *BasePlugin) DB() DBProxy {
	return p.dbProxy
}

// Cache 获取缓存代理
func (p *BasePlugin) Cache() CacheProxy {
	return p.cache
}

// PluginID 获取插件ID
func (p *BasePlugin) PluginID() string {
	return p.pluginID
}

// Init 初始化基础插件
func (p *BasePlugin) Init(manifestPath string) error {
	manifest, err := LoadManifest(manifestPath)
	if err != nil {
		return fmt.Errorf("load manifest: %w", err)
	}
	p.info = manifest
	p.pluginID = manifest.Plugin.ID
	return nil
}

func (p *BasePlugin) Manifest() *PluginManifest {
	return p.info
}

// GetInfo 默认获取插件信息
func (p *BasePlugin) GetInfo(ctx context.Context) *PluginInfo {
	if p.info == nil {
		return &PluginInfo{ID: "unknown"}
	}
	return &PluginInfo{
		ID:          p.info.Plugin.ID,
		Name:        p.info.Plugin.Name,
		Version:     p.info.Plugin.Version,
		Description: p.info.Plugin.Description,
		DBTables:    p.info.Permissions.DBTables,
	}
}

// Shutdown 默认关闭实现
func (p *BasePlugin) Shutdown(ctx context.Context) error {
	return nil
}

// ================ JSON 响应助手 ================

// JSON 返回 JSON 响应
func JSON(data interface{}) *Response {
	body, _ := json.Marshal(map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    data,
	})
	return &Response{
		StatusCode: 200,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       body,
	}
}

// ErrorJSON 返回错误 JSON 响应
func ErrorJSON(code int, message string) *Response {
	body, _ := json.Marshal(map[string]interface{}{
		"code":    code,
		"message": message,
	})
	return &Response{
		StatusCode: 200,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       body,
	}
}

// SuccessJSON 返回成功 JSON 响应（自定义消息）
func SuccessJSON(message string, data interface{}) *Response {
	body, _ := json.Marshal(map[string]interface{}{
		"code":    0,
		"message": message,
		"data":    data,
	})
	return &Response{
		StatusCode: 200,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       body,
	}
}

// NotFound 返回 404
func NotFound() *Response {
	return &Response{
		StatusCode: 404,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       []byte(`{"code":404,"message":"not found"}`),
	}
}

// ================ gRPC 插件服务实现 ================

// GRPCPlugin 实现 hashicorp/go-plugin 的 GRPCPlugin 接口
type GRPCPlugin struct {
	plugin.Plugin
	Impl Plugin
}

func (p *GRPCPlugin) GRPCServer(broker *plugin.GRPCBroker, s *grpc.Server) error {
	pluginproto.RegisterPluginServiceServer(s, &grpcPluginServer{impl: p.Impl})
	return nil
}

func (p *GRPCPlugin) GRPCClient(ctx context.Context, broker *plugin.GRPCBroker, c *grpc.ClientConn) (interface{}, error) {
	return pluginproto.NewPluginServiceClient(c), nil
}

// grpcPluginServer 实现 PluginServiceServer
type grpcPluginServer struct {
	pluginproto.UnimplementedPluginServiceServer
	impl Plugin
}

func (s *grpcPluginServer) Health(ctx context.Context, req *pluginproto.HealthRequest) (*pluginproto.HealthResponse, error) {
	return &pluginproto.HealthResponse{Healthy: true, Message: "ok"}, nil
}

func (s *grpcPluginServer) GetInfo(ctx context.Context, req *pluginproto.GetInfoRequest) (*pluginproto.PluginInfo, error) {
	info := s.impl.GetInfo(ctx)
	pi := &pluginproto.PluginInfo{
		Id:          info.ID,
		Name:        info.Name,
		Version:     info.Version,
		Description: info.Description,
		DbTables:    info.DBTables,
	}

	// 转换路由
	for _, r := range info.Routes {
		pi.Routes = append(pi.Routes, &pluginproto.RouteInfo{
			Path:    r.Path,
			Method:  r.Method,
			Summary: r.Summary,
		})
	}

	// 转换菜单
	for _, m := range info.Menus {
		pi.Menus = append(pi.Menus, convertMenuInfo(&m))
	}

	// 转换前端信息
	if info.Frontend != nil {
		pi.Frontend = &pluginproto.FrontendInfo{
			Enabled: info.Frontend.Enabled,
			Version: info.Frontend.Version,
		}
	}

	return pi, nil
}

func (s *grpcPluginServer) HandleRequest(ctx context.Context, req *pluginproto.HttpRequest) (*pluginproto.HttpResponse, error) {
	sdkReq := &Request{
		Method:   req.Method,
		Path:     req.Path,
		Headers:  req.Headers,
		Query:    req.Query,
		Body:     req.Body,
		UserId:   req.UserId,
		Username: req.Username,
		Roles:    req.Roles,
	}

	resp := s.impl.HandleRequest(ctx, sdkReq)
	if resp == nil {
		return &pluginproto.HttpResponse{
			StatusCode: 500,
			Body:       []byte(`{"code":500,"message":"internal error"}`),
		}, nil
	}

	return &pluginproto.HttpResponse{
		StatusCode: int32(resp.StatusCode),
		Headers:    resp.Headers,
		Body:       resp.Body,
	}, nil
}

func (s *grpcPluginServer) Shutdown(ctx context.Context, req *pluginproto.ShutdownRequest) (*pluginproto.ShutdownResponse, error) {
	if err := s.impl.Shutdown(ctx); err != nil {
		return &pluginproto.ShutdownResponse{Accepted: false}, err
	}
	return &pluginproto.ShutdownResponse{Accepted: true}, nil
}

func convertMenuInfo(m *MenuInfo) *pluginproto.MenuInfo {
	mi := &pluginproto.MenuInfo{
		Name:   m.Name,
		Icon:   m.Icon,
		Path:   m.Path,
		Order:  int32(m.Order),
		Hidden: m.Hidden,
	}
	for _, child := range m.Children {
		mi.Children = append(mi.Children, convertMenuInfo(&child))
	}
	return mi
}

// ================ Serve 启动插件 ================

// Serve 启动插件服务
// pluginImpl 为插件实现
func Serve(pluginImpl Plugin) {
	// 尝试加载 plugin.toml
	manifestPath := "plugin.toml"
	if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
		// 尝试其他路径
		manifestPath = "../plugin.toml"
	}

	// 读取 handshake 密钥
	handshakeKey := "eleadmin-plugin-default"
	if manifest, err := LoadManifest(manifestPath); err == nil {
		handshakeKey = manifest.Backend.Handshake
	}

	handshake := plugin.HandshakeConfig{
		ProtocolVersion:  1,
		MagicCookieKey:   "ELEADMIN_PLUGIN",
		MagicCookieValue: handshakeKey,
	}

	pluginMap := map[string]plugin.Plugin{
		"plugin": &GRPCPlugin{Impl: pluginImpl},
	}

	// 捕获信号，优雅退出
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		pluginImpl.Shutdown(context.Background())
		os.Exit(0)
	}()

	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: handshake,
		Plugins:         pluginMap,
		GRPCServer:      plugin.DefaultGRPCServer,
	})
}
