package sdk

import (
	"os"

	"github.com/BurntSushi/toml"
)

// PluginManifest 插件清单结构（对应 plugin.toml）
type PluginManifest struct {
	Plugin        PluginMetaToml    `toml:"plugin"`
	Backend       BackendMetaToml   `toml:"backend"`
	Permissions   PermissionMetaToml `toml:"permissions"`
	Frontend      FrontendMetaToml  `toml:"frontend"`
	Menus         []MenuMetaToml    `toml:"menus"`
	BackendRoutes BackendRoutesToml `toml:"backend.routes"`
}

// PluginMetaToml 插件基本信息
type PluginMetaToml struct {
	ID            string `toml:"id"`
	Name          string `toml:"name"`
	Version       string `toml:"version"`
	Description   string `toml:"description"`
	Author        string `toml:"author"`
	Website       string `toml:"website"`
	License       string `toml:"license"`
	MinAppVersion string `toml:"minAppVersion"`
}

// BackendMetaToml 后端信息
type BackendMetaToml struct {
	Entry     string `toml:"entry"`
	Protocol  string `toml:"protocol"`
	Handshake string `toml:"handshake"`
}

// PermissionMetaToml 权限信息
type PermissionMetaToml struct {
	DBTables []string `toml:"dbTables"`
}

// FrontendMetaToml 前端信息
type FrontendMetaToml struct {
	Enabled bool               `toml:"enabled"`
	Version string             `toml:"version"`
	Routes  []FrontendRouteToml `toml:"routes"`
}

// FrontendRouteToml 前端路由信息
type FrontendRouteToml struct {
	Path      string `toml:"path"`
	Name      string `toml:"name"`
	Component string `toml:"component"`
	Title     string `toml:"title"`
	Icon      string `toml:"icon"`
	Hidden    bool   `toml:"hidden"`
}

// MenuMetaToml 菜单信息
type MenuMetaToml struct {
	Name     string        `toml:"name"`
	Icon     string        `toml:"icon"`
	Order    int           `toml:"order"`
	Children []MenuItemToml `toml:"children"`
}

// MenuItemToml 菜单子项
type MenuItemToml struct {
	Name string `toml:"name"`
	Path string `toml:"path"`
	Icon string `toml:"icon"`
}

// BackendRoutesToml 后端路由信息
type BackendRoutesToml struct {
	Prefix      string        `toml:"prefix"`
	Definitions []RouteDefToml `toml:"definitions"`
}

// RouteDefToml 路由定义
type RouteDefToml struct {
	Path    string `toml:"path"`
	Method  string `toml:"method"`
	Summary string `toml:"summary"`
}

// LoadManifest 从文件加载插件清单
func LoadManifest(path string) (*PluginManifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var manifest PluginManifest
	if err := toml.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}

	return &manifest, nil
}
