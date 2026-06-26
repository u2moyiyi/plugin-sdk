// Code generated manually. DO NOT EDIT.

package proto

import (
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/runtime/protoimpl"
)

// ================ HTTP 请求/响应 ================

type HttpRequest struct {
	state    protoimpl.MessageState
	Method   string            `protobuf:"bytes,1,opt,name=method,proto3" json:"method,omitempty"`
	Path     string            `protobuf:"bytes,2,opt,name=path,proto3" json:"path,omitempty"`
	Headers  map[string]string `protobuf:"bytes,3,rep,name=headers,proto3" json:"headers,omitempty" protobuf_key:"bytes,1,opt,name=key,proto3" protobuf_val:"bytes,2,opt,name=value,proto3"`
	Query    map[string]string `protobuf:"bytes,4,rep,name=query,proto3" json:"query,omitempty" protobuf_key:"bytes,1,opt,name=key,proto3" protobuf_val:"bytes,2,opt,name=value,proto3"`
	Body     []byte            `protobuf:"bytes,5,opt,name=body,proto3" json:"body,omitempty"`
	UserId   string            `protobuf:"bytes,6,opt,name=userId,proto3" json:"userId,omitempty"`
	Username string            `protobuf:"bytes,7,opt,name=username,proto3" json:"username,omitempty"`
	Roles    []string          `protobuf:"bytes,8,rep,name=roles,proto3" json:"roles,omitempty"`
}

func (*HttpRequest) ProtoReflect() protoreflect.Message { return nil }

type HttpResponse struct {
	state      protoimpl.MessageState
	StatusCode int32             `protobuf:"varint,1,opt,name=status_code,json=statusCode,proto3" json:"status_code,omitempty"`
	Headers    map[string]string `protobuf:"bytes,2,rep,name=headers,proto3" json:"headers,omitempty" protobuf_key:"bytes,1,opt,name=key,proto3" protobuf_val:"bytes,2,opt,name=value,proto3"`
	Body       []byte            `protobuf:"bytes,3,opt,name=body,proto3" json:"body,omitempty"`
}

func (*HttpResponse) ProtoReflect() protoreflect.Message { return nil }

// ================ 数据库 ================

type DBExecRequest struct {
	state    protoimpl.MessageState
	Sql      string   `protobuf:"bytes,1,opt,name=sql,proto3" json:"sql,omitempty"`
	Table    string   `protobuf:"bytes,2,opt,name=table,proto3" json:"table,omitempty"`
	PluginId string   `protobuf:"bytes,3,opt,name=pluginId,proto3" json:"pluginId,omitempty"`
	Args     []string `protobuf:"bytes,4,rep,name=args,proto3" json:"args,omitempty"`
}

func (*DBExecRequest) ProtoReflect() protoreflect.Message { return nil }

type DBExecResponse struct {
	state        protoimpl.MessageState
	RowsAffected int64  `protobuf:"varint,1,opt,name=rows_affected,json=rowsAffected,proto3" json:"rows_affected,omitempty"`
	LastInsertId int64  `protobuf:"varint,2,opt,name=last_insert_id,json=lastInsertId,proto3" json:"last_insert_id,omitempty"`
	Error        string `protobuf:"bytes,3,opt,name=error,proto3" json:"error,omitempty"`
}

func (*DBExecResponse) ProtoReflect() protoreflect.Message { return nil }

type DBQueryRequest struct {
	state    protoimpl.MessageState
	Sql      string   `protobuf:"bytes,1,opt,name=sql,proto3" json:"sql,omitempty"`
	Table    string   `protobuf:"bytes,2,opt,name=table,proto3" json:"table,omitempty"`
	PluginId string   `protobuf:"bytes,3,opt,name=pluginId,proto3" json:"pluginId,omitempty"`
	Args     []string `protobuf:"bytes,4,rep,name=args,proto3" json:"args,omitempty"`
}

func (*DBQueryRequest) ProtoReflect() protoreflect.Message { return nil }

type DBQueryResponse struct {
	state protoimpl.MessageState
	Rows  []*Row `protobuf:"bytes,1,rep,name=rows,proto3" json:"rows,omitempty"`
	Error string `protobuf:"bytes,2,opt,name=error,proto3" json:"error,omitempty"`
}

func (*DBQueryResponse) ProtoReflect() protoreflect.Message { return nil }

type DBQueryOneRequest struct {
	state    protoimpl.MessageState
	Sql      string   `protobuf:"bytes,1,opt,name=sql,proto3" json:"sql,omitempty"`
	Table    string   `protobuf:"bytes,2,opt,name=table,proto3" json:"table,omitempty"`
	PluginId string   `protobuf:"bytes,3,opt,name=pluginId,proto3" json:"pluginId,omitempty"`
	Args     []string `protobuf:"bytes,4,rep,name=args,proto3" json:"args,omitempty"`
}

func (*DBQueryOneRequest) ProtoReflect() protoreflect.Message { return nil }

type DBQueryOneResponse struct {
	state protoimpl.MessageState
	Row   *Row   `protobuf:"bytes,1,opt,name=row,proto3" json:"row,omitempty"`
	Error string `protobuf:"bytes,2,opt,name=error,proto3" json:"error,omitempty"`
}

func (*DBQueryOneResponse) ProtoReflect() protoreflect.Message { return nil }

type Row struct {
	state  protoimpl.MessageState
	Values map[string]string `protobuf:"bytes,1,rep,name=values,proto3" json:"values,omitempty" protobuf_key:"bytes,1,opt,name=key,proto3" protobuf_val:"bytes,2,opt,name=value,proto3"`
}

func (*Row) ProtoReflect() protoreflect.Message { return nil }

type DBInsertRequest struct {
	state    protoimpl.MessageState
	Table    string            `protobuf:"bytes,1,opt,name=table,proto3" json:"table,omitempty"`
	PluginId string            `protobuf:"bytes,2,opt,name=pluginId,proto3" json:"pluginId,omitempty"`
	Data     map[string]string `protobuf:"bytes,3,rep,name=data,proto3" json:"data,omitempty" protobuf_key:"bytes,1,opt,name=key,proto3" protobuf_val:"bytes,2,opt,name=value,proto3"`
}

func (*DBInsertRequest) ProtoReflect() protoreflect.Message { return nil }

type DBInsertResponse struct {
	state        protoimpl.MessageState
	LastInsertId int64  `protobuf:"varint,1,opt,name=last_insert_id,json=lastInsertId,proto3" json:"last_insert_id,omitempty"`
	Error        string `protobuf:"bytes,2,opt,name=error,proto3" json:"error,omitempty"`
}

func (*DBInsertResponse) ProtoReflect() protoreflect.Message { return nil }

type DBUpdateRequest struct {
	state    protoimpl.MessageState
	Sql      string   `protobuf:"bytes,1,opt,name=sql,proto3" json:"sql,omitempty"`
	Table    string   `protobuf:"bytes,2,opt,name=table,proto3" json:"table,omitempty"`
	PluginId string   `protobuf:"bytes,3,opt,name=pluginId,proto3" json:"pluginId,omitempty"`
	Args     []string `protobuf:"bytes,4,rep,name=args,proto3" json:"args,omitempty"`
}

func (*DBUpdateRequest) ProtoReflect() protoreflect.Message { return nil }

type DBUpdateResponse struct {
	state        protoimpl.MessageState
	RowsAffected int64  `protobuf:"varint,1,opt,name=rows_affected,json=rowsAffected,proto3" json:"rows_affected,omitempty"`
	Error        string `protobuf:"bytes,2,opt,name=error,proto3" json:"error,omitempty"`
}

func (*DBUpdateResponse) ProtoReflect() protoreflect.Message { return nil }

type DBDeleteRequest struct {
	state    protoimpl.MessageState
	Sql      string   `protobuf:"bytes,1,opt,name=sql,proto3" json:"sql,omitempty"`
	Table    string   `protobuf:"bytes,2,opt,name=table,proto3" json:"table,omitempty"`
	PluginId string   `protobuf:"bytes,3,opt,name=pluginId,proto3" json:"pluginId,omitempty"`
	Args     []string `protobuf:"bytes,4,rep,name=args,proto3" json:"args,omitempty"`
}

func (*DBDeleteRequest) ProtoReflect() protoreflect.Message { return nil }

type DBDeleteResponse struct {
	state        protoimpl.MessageState
	RowsAffected int64  `protobuf:"varint,1,opt,name=rows_affected,json=rowsAffected,proto3" json:"rows_affected,omitempty"`
	Error        string `protobuf:"bytes,2,opt,name=error,proto3" json:"error,omitempty"`
}

func (*DBDeleteResponse) ProtoReflect() protoreflect.Message { return nil }

// ================ 缓存 ================

type CacheGetRequest struct {
	state    protoimpl.MessageState
	Key      string `protobuf:"bytes,1,opt,name=key,proto3" json:"key,omitempty"`
	PluginId string `protobuf:"bytes,2,opt,name=pluginId,proto3" json:"pluginId,omitempty"`
}

func (*CacheGetRequest) ProtoReflect() protoreflect.Message { return nil }

type CacheGetResponse struct {
	state protoimpl.MessageState
	Value string `protobuf:"bytes,1,opt,name=value,proto3" json:"value,omitempty"`
	Found bool   `protobuf:"varint,2,opt,name=found,proto3" json:"found,omitempty"`
}

func (*CacheGetResponse) ProtoReflect() protoreflect.Message { return nil }

type CacheSetRequest struct {
	state    protoimpl.MessageState
	Key      string `protobuf:"bytes,1,opt,name=key,proto3" json:"key,omitempty"`
	Value    string `protobuf:"bytes,2,opt,name=value,proto3" json:"value,omitempty"`
	TtlSec   int64  `protobuf:"varint,3,opt,name=ttl_sec,json=ttlSec,proto3" json:"ttl_sec,omitempty"`
	PluginId string `protobuf:"bytes,4,opt,name=pluginId,proto3" json:"pluginId,omitempty"`
}

func (*CacheSetRequest) ProtoReflect() protoreflect.Message { return nil }

type CacheSetResponse struct {
	state   protoimpl.MessageState
	Success bool `protobuf:"varint,1,opt,name=success,proto3" json:"success,omitempty"`
}

func (*CacheSetResponse) ProtoReflect() protoreflect.Message { return nil }

// ================ 配置 ================

type GetConfigRequest struct {
	state    protoimpl.MessageState
	Key      string `protobuf:"bytes,1,opt,name=key,proto3" json:"key,omitempty"`
	PluginId string `protobuf:"bytes,2,opt,name=pluginId,proto3" json:"pluginId,omitempty"`
}

func (*GetConfigRequest) ProtoReflect() protoreflect.Message { return nil }

type GetConfigResponse struct {
	state protoimpl.MessageState
	Value string `protobuf:"bytes,1,opt,name=value,proto3" json:"value,omitempty"`
}

func (*GetConfigResponse) ProtoReflect() protoreflect.Message { return nil }

// ================ 日志 ================

type LogRequest struct {
	state    protoimpl.MessageState
	Level    string `protobuf:"bytes,1,opt,name=level,proto3" json:"level,omitempty"`
	Message  string `protobuf:"bytes,2,opt,name=message,proto3" json:"message,omitempty"`
	PluginId string `protobuf:"bytes,3,opt,name=pluginId,proto3" json:"pluginId,omitempty"`
}

func (*LogRequest) ProtoReflect() protoreflect.Message { return nil }

type LogResponse struct {
	state protoimpl.MessageState
}

func (*LogResponse) ProtoReflect() protoreflect.Message { return nil }

// ================ 插件信息 ================

type PluginInfo struct {
	state       protoimpl.MessageState
	Id          string          `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Name        string          `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
	Version     string          `protobuf:"bytes,3,opt,name=version,proto3" json:"version,omitempty"`
	Description string          `protobuf:"bytes,4,opt,name=description,proto3" json:"description,omitempty"`
	DbTables    []string        `protobuf:"bytes,5,rep,name=db_tables,json=dbTables,proto3" json:"db_tables,omitempty"`
	Routes      []*RouteInfo    `protobuf:"bytes,6,rep,name=routes,proto3" json:"routes,omitempty"`
	Menus       []*MenuInfo     `protobuf:"bytes,7,rep,name=menus,proto3" json:"menus,omitempty"`
	Frontend    *FrontendInfo   `protobuf:"bytes,8,opt,name=frontend,proto3" json:"frontend,omitempty"`
}

func (*PluginInfo) ProtoReflect() protoreflect.Message { return nil }

type RouteInfo struct {
	state   protoimpl.MessageState
	Path    string `protobuf:"bytes,1,opt,name=path,proto3" json:"path,omitempty"`
	Method  string `protobuf:"bytes,2,opt,name=method,proto3" json:"method,omitempty"`
	Summary string `protobuf:"bytes,3,opt,name=summary,proto3" json:"summary,omitempty"`
}

func (*RouteInfo) ProtoReflect() protoreflect.Message { return nil }

type MenuInfo struct {
	state    protoimpl.MessageState
	Name     string      `protobuf:"bytes,1,opt,name=name,proto3" json:"name,omitempty"`
	Icon     string      `protobuf:"bytes,2,opt,name=icon,proto3" json:"icon,omitempty"`
	Path     string      `protobuf:"bytes,3,opt,name=path,proto3" json:"path,omitempty"`
	Order    int32       `protobuf:"varint,4,opt,name=order,proto3" json:"order,omitempty"`
	Hidden   bool        `protobuf:"varint,5,opt,name=hidden,proto3" json:"hidden,omitempty"`
	Children []*MenuInfo `protobuf:"bytes,6,rep,name=children,proto3" json:"children,omitempty"`
}

func (*MenuInfo) ProtoReflect() protoreflect.Message { return nil }

type FrontendInfo struct {
	state   protoimpl.MessageState
	Enabled bool             `protobuf:"varint,1,opt,name=enabled,proto3" json:"enabled,omitempty"`
	Version string           `protobuf:"bytes,2,opt,name=version,proto3" json:"version,omitempty"`
	Routes  []*FrontendRoute `protobuf:"bytes,3,rep,name=routes,proto3" json:"routes,omitempty"`
}

func (*FrontendInfo) ProtoReflect() protoreflect.Message { return nil }

type FrontendRoute struct {
	state     protoimpl.MessageState
	Path      string `protobuf:"bytes,1,opt,name=path,proto3" json:"path,omitempty"`
	Name      string `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
	Component string `protobuf:"bytes,3,opt,name=component,proto3" json:"component,omitempty"`
	Title     string `protobuf:"bytes,4,opt,name=title,proto3" json:"title,omitempty"`
	Icon      string `protobuf:"bytes,5,opt,name=icon,proto3" json:"icon,omitempty"`
	Hidden    bool   `protobuf:"varint,6,opt,name=hidden,proto3" json:"hidden,omitempty"`
}

func (*FrontendRoute) ProtoReflect() protoreflect.Message { return nil }

// ================ 通用 ================

type HealthRequest struct {
	state protoimpl.MessageState
}

func (*HealthRequest) ProtoReflect() protoreflect.Message { return nil }

type HealthResponse struct {
	state   protoimpl.MessageState
	Healthy bool   `protobuf:"varint,1,opt,name=healthy,proto3" json:"healthy,omitempty"`
	Message string `protobuf:"bytes,2,opt,name=message,proto3" json:"message,omitempty"`
}

func (*HealthResponse) ProtoReflect() protoreflect.Message { return nil }

type GetInfoRequest struct {
	state protoimpl.MessageState
}

func (*GetInfoRequest) ProtoReflect() protoreflect.Message { return nil }

type ShutdownRequest struct {
	state protoimpl.MessageState
	Force bool `protobuf:"varint,1,opt,name=force,proto3" json:"force,omitempty"`
}

func (*ShutdownRequest) ProtoReflect() protoreflect.Message { return nil }

type ShutdownResponse struct {
	state    protoimpl.MessageState
	Accepted bool `protobuf:"varint,1,opt,name=accepted,proto3" json:"accepted,omitempty"`
}

func (*ShutdownResponse) ProtoReflect() protoreflect.Message { return nil }
