// Code generated manually for gRPC services. DO NOT EDIT.

package proto

import (
	"context"

	"google.golang.org/grpc"
)

// =============================================
// PluginService: 插件向主程序暴露的服务
// =============================================

// PluginServiceServer is the server API for PluginService.
type PluginServiceServer interface {
	Health(context.Context, *HealthRequest) (*HealthResponse, error)
	GetInfo(context.Context, *GetInfoRequest) (*PluginInfo, error)
	HandleRequest(context.Context, *HttpRequest) (*HttpResponse, error)
	Shutdown(context.Context, *ShutdownRequest) (*ShutdownResponse, error)
	mustEmbedUnimplementedPluginServiceServer()
}

// UnimplementedPluginServiceServer provides default implementations.
type UnimplementedPluginServiceServer struct{}

func (UnimplementedPluginServiceServer) Health(context.Context, *HealthRequest) (*HealthResponse, error) {
	return nil, statusError(12, "method Health not implemented")
}
func (UnimplementedPluginServiceServer) GetInfo(context.Context, *GetInfoRequest) (*PluginInfo, error) {
	return nil, statusError(12, "method GetInfo not implemented")
}
func (UnimplementedPluginServiceServer) HandleRequest(context.Context, *HttpRequest) (*HttpResponse, error) {
	return nil, statusError(12, "method HandleRequest not implemented")
}
func (UnimplementedPluginServiceServer) Shutdown(context.Context, *ShutdownRequest) (*ShutdownResponse, error) {
	return nil, statusError(12, "method Shutdown not implemented")
}
func (UnimplementedPluginServiceServer) mustEmbedUnimplementedPluginServiceServer() {}

// UnsafePluginServiceServer may be embedded to opt out of forward compatibility.
type UnsafePluginServiceServer interface {
	mustEmbedUnimplementedPluginServiceServer()
}

func RegisterPluginServiceServer(s grpc.ServiceRegistrar, srv PluginServiceServer) {
	s.RegisterService(&PluginService_ServiceDesc, srv)
}

func _PluginService_Health_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(HealthRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PluginServiceServer).Health(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plugin.PluginService/Health"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PluginServiceServer).Health(ctx, req.(*HealthRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PluginService_GetInfo_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetInfoRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PluginServiceServer).GetInfo(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plugin.PluginService/GetInfo"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PluginServiceServer).GetInfo(ctx, req.(*GetInfoRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PluginService_HandleRequest_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(HttpRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PluginServiceServer).HandleRequest(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plugin.PluginService/HandleRequest"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PluginServiceServer).HandleRequest(ctx, req.(*HttpRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PluginService_Shutdown_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ShutdownRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PluginServiceServer).Shutdown(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plugin.PluginService/Shutdown"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PluginServiceServer).Shutdown(ctx, req.(*ShutdownRequest))
	}
	return interceptor(ctx, in, info, handler)
}

// PluginService_ServiceDesc is the grpc.ServiceDesc for PluginService.
var PluginService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "plugin.PluginService",
	HandlerType: (*PluginServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "Health", Handler: _PluginService_Health_Handler},
		{MethodName: "GetInfo", Handler: _PluginService_GetInfo_Handler},
		{MethodName: "HandleRequest", Handler: _PluginService_HandleRequest_Handler},
		{MethodName: "Shutdown", Handler: _PluginService_Shutdown_Handler},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "plugin.proto",
}

// =============================================
// PluginServiceClient
// =============================================

// PluginServiceClient is the client API for PluginService.
type PluginServiceClient interface {
	Health(ctx context.Context, in *HealthRequest, opts ...grpc.CallOption) (*HealthResponse, error)
	GetInfo(ctx context.Context, in *GetInfoRequest, opts ...grpc.CallOption) (*PluginInfo, error)
	HandleRequest(ctx context.Context, in *HttpRequest, opts ...grpc.CallOption) (*HttpResponse, error)
	Shutdown(ctx context.Context, in *ShutdownRequest, opts ...grpc.CallOption) (*ShutdownResponse, error)
}

type pluginServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewPluginServiceClient(cc grpc.ClientConnInterface) PluginServiceClient {
	return &pluginServiceClient{cc}
}

func (c *pluginServiceClient) Health(ctx context.Context, in *HealthRequest, opts ...grpc.CallOption) (*HealthResponse, error) {
	out := new(HealthResponse)
	err := c.cc.Invoke(ctx, "/plugin.PluginService/Health", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *pluginServiceClient) GetInfo(ctx context.Context, in *GetInfoRequest, opts ...grpc.CallOption) (*PluginInfo, error) {
	out := new(PluginInfo)
	err := c.cc.Invoke(ctx, "/plugin.PluginService/GetInfo", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *pluginServiceClient) HandleRequest(ctx context.Context, in *HttpRequest, opts ...grpc.CallOption) (*HttpResponse, error) {
	out := new(HttpResponse)
	err := c.cc.Invoke(ctx, "/plugin.PluginService/HandleRequest", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *pluginServiceClient) Shutdown(ctx context.Context, in *ShutdownRequest, opts ...grpc.CallOption) (*ShutdownResponse, error) {
	out := new(ShutdownResponse)
	err := c.cc.Invoke(ctx, "/plugin.PluginService/Shutdown", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// =============================================
// HostService: 主程序向插件暴露的服务
// =============================================

// HostServiceServer is the server API for HostService.
type HostServiceServer interface {
	DBExec(context.Context, *DBExecRequest) (*DBExecResponse, error)
	DBQuery(context.Context, *DBQueryRequest) (*DBQueryResponse, error)
	DBQueryOne(context.Context, *DBQueryOneRequest) (*DBQueryOneResponse, error)
	DBInsert(context.Context, *DBInsertRequest) (*DBInsertResponse, error)
	DBUpdate(context.Context, *DBUpdateRequest) (*DBUpdateResponse, error)
	DBDelete(context.Context, *DBDeleteRequest) (*DBDeleteResponse, error)
	CacheGet(context.Context, *CacheGetRequest) (*CacheGetResponse, error)
	CacheSet(context.Context, *CacheSetRequest) (*CacheSetResponse, error)
	GetConfig(context.Context, *GetConfigRequest) (*GetConfigResponse, error)
	Log(context.Context, *LogRequest) (*LogResponse, error)
	mustEmbedUnimplementedHostServiceServer()
}

// UnimplementedHostServiceServer provides default implementations.
type UnimplementedHostServiceServer struct{}

func (UnimplementedHostServiceServer) DBExec(context.Context, *DBExecRequest) (*DBExecResponse, error) {
	return nil, statusError(12, "method DBExec not implemented")
}
func (UnimplementedHostServiceServer) DBQuery(context.Context, *DBQueryRequest) (*DBQueryResponse, error) {
	return nil, statusError(12, "method DBQuery not implemented")
}
func (UnimplementedHostServiceServer) DBQueryOne(context.Context, *DBQueryOneRequest) (*DBQueryOneResponse, error) {
	return nil, statusError(12, "method DBQueryOne not implemented")
}
func (UnimplementedHostServiceServer) DBInsert(context.Context, *DBInsertRequest) (*DBInsertResponse, error) {
	return nil, statusError(12, "method DBInsert not implemented")
}
func (UnimplementedHostServiceServer) DBUpdate(context.Context, *DBUpdateRequest) (*DBUpdateResponse, error) {
	return nil, statusError(12, "method DBUpdate not implemented")
}
func (UnimplementedHostServiceServer) DBDelete(context.Context, *DBDeleteRequest) (*DBDeleteResponse, error) {
	return nil, statusError(12, "method DBDelete not implemented")
}
func (UnimplementedHostServiceServer) CacheGet(context.Context, *CacheGetRequest) (*CacheGetResponse, error) {
	return nil, statusError(12, "method CacheGet not implemented")
}
func (UnimplementedHostServiceServer) CacheSet(context.Context, *CacheSetRequest) (*CacheSetResponse, error) {
	return nil, statusError(12, "method CacheSet not implemented")
}
func (UnimplementedHostServiceServer) GetConfig(context.Context, *GetConfigRequest) (*GetConfigResponse, error) {
	return nil, statusError(12, "method GetConfig not implemented")
}
func (UnimplementedHostServiceServer) Log(context.Context, *LogRequest) (*LogResponse, error) {
	return nil, statusError(12, "method Log not implemented")
}
func (UnimplementedHostServiceServer) mustEmbedUnimplementedHostServiceServer() {}

func RegisterHostServiceServer(s grpc.ServiceRegistrar, srv HostServiceServer) {
	s.RegisterService(&HostService_ServiceDesc, srv)
}

func _HostService_DBExec_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DBExecRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(HostServiceServer).DBExec(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plugin.HostService/DBExec"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(HostServiceServer).DBExec(ctx, req.(*DBExecRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _HostService_DBQuery_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DBQueryRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(HostServiceServer).DBQuery(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plugin.HostService/DBQuery"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(HostServiceServer).DBQuery(ctx, req.(*DBQueryRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _HostService_DBQueryOne_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DBQueryOneRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(HostServiceServer).DBQueryOne(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plugin.HostService/DBQueryOne"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(HostServiceServer).DBQueryOne(ctx, req.(*DBQueryOneRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _HostService_DBInsert_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DBInsertRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(HostServiceServer).DBInsert(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plugin.HostService/DBInsert"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(HostServiceServer).DBInsert(ctx, req.(*DBInsertRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _HostService_DBUpdate_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DBUpdateRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(HostServiceServer).DBUpdate(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plugin.HostService/DBUpdate"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(HostServiceServer).DBUpdate(ctx, req.(*DBUpdateRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _HostService_DBDelete_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DBDeleteRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(HostServiceServer).DBDelete(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plugin.HostService/DBDelete"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(HostServiceServer).DBDelete(ctx, req.(*DBDeleteRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _HostService_CacheGet_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CacheGetRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(HostServiceServer).CacheGet(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plugin.HostService/CacheGet"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(HostServiceServer).CacheGet(ctx, req.(*CacheGetRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _HostService_CacheSet_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CacheSetRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(HostServiceServer).CacheSet(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plugin.HostService/CacheSet"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(HostServiceServer).CacheSet(ctx, req.(*CacheSetRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _HostService_GetConfig_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetConfigRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(HostServiceServer).GetConfig(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plugin.HostService/GetConfig"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(HostServiceServer).GetConfig(ctx, req.(*GetConfigRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _HostService_Log_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(LogRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(HostServiceServer).Log(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/plugin.HostService/Log"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(HostServiceServer).Log(ctx, req.(*LogRequest))
	}
	return interceptor(ctx, in, info, handler)
}

// HostService_ServiceDesc is the grpc.ServiceDesc for HostService.
var HostService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "plugin.HostService",
	HandlerType: (*HostServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "DBExec", Handler: _HostService_DBExec_Handler},
		{MethodName: "DBQuery", Handler: _HostService_DBQuery_Handler},
		{MethodName: "DBQueryOne", Handler: _HostService_DBQueryOne_Handler},
		{MethodName: "DBInsert", Handler: _HostService_DBInsert_Handler},
		{MethodName: "DBUpdate", Handler: _HostService_DBUpdate_Handler},
		{MethodName: "DBDelete", Handler: _HostService_DBDelete_Handler},
		{MethodName: "CacheGet", Handler: _HostService_CacheGet_Handler},
		{MethodName: "CacheSet", Handler: _HostService_CacheSet_Handler},
		{MethodName: "GetConfig", Handler: _HostService_GetConfig_Handler},
		{MethodName: "Log", Handler: _HostService_Log_Handler},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "plugin.proto",
}

// =============================================
// HostServiceClient
// =============================================

// HostServiceClient is the client API for HostService.
type HostServiceClient interface {
	DBExec(ctx context.Context, in *DBExecRequest, opts ...grpc.CallOption) (*DBExecResponse, error)
	DBQuery(ctx context.Context, in *DBQueryRequest, opts ...grpc.CallOption) (*DBQueryResponse, error)
	DBQueryOne(ctx context.Context, in *DBQueryOneRequest, opts ...grpc.CallOption) (*DBQueryOneResponse, error)
	DBInsert(ctx context.Context, in *DBInsertRequest, opts ...grpc.CallOption) (*DBInsertResponse, error)
	DBUpdate(ctx context.Context, in *DBUpdateRequest, opts ...grpc.CallOption) (*DBUpdateResponse, error)
	DBDelete(ctx context.Context, in *DBDeleteRequest, opts ...grpc.CallOption) (*DBDeleteResponse, error)
	CacheGet(ctx context.Context, in *CacheGetRequest, opts ...grpc.CallOption) (*CacheGetResponse, error)
	CacheSet(ctx context.Context, in *CacheSetRequest, opts ...grpc.CallOption) (*CacheSetResponse, error)
	GetConfig(ctx context.Context, in *GetConfigRequest, opts ...grpc.CallOption) (*GetConfigResponse, error)
	Log(ctx context.Context, in *LogRequest, opts ...grpc.CallOption) (*LogResponse, error)
}

type hostServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewHostServiceClient(cc grpc.ClientConnInterface) HostServiceClient {
	return &hostServiceClient{cc}
}

func (c *hostServiceClient) DBExec(ctx context.Context, in *DBExecRequest, opts ...grpc.CallOption) (*DBExecResponse, error) {
	out := new(DBExecResponse)
	err := c.cc.Invoke(ctx, "/plugin.HostService/DBExec", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *hostServiceClient) DBQuery(ctx context.Context, in *DBQueryRequest, opts ...grpc.CallOption) (*DBQueryResponse, error) {
	out := new(DBQueryResponse)
	err := c.cc.Invoke(ctx, "/plugin.HostService/DBQuery", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *hostServiceClient) DBQueryOne(ctx context.Context, in *DBQueryOneRequest, opts ...grpc.CallOption) (*DBQueryOneResponse, error) {
	out := new(DBQueryOneResponse)
	err := c.cc.Invoke(ctx, "/plugin.HostService/DBQueryOne", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *hostServiceClient) DBInsert(ctx context.Context, in *DBInsertRequest, opts ...grpc.CallOption) (*DBInsertResponse, error) {
	out := new(DBInsertResponse)
	err := c.cc.Invoke(ctx, "/plugin.HostService/DBInsert", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *hostServiceClient) DBUpdate(ctx context.Context, in *DBUpdateRequest, opts ...grpc.CallOption) (*DBUpdateResponse, error) {
	out := new(DBUpdateResponse)
	err := c.cc.Invoke(ctx, "/plugin.HostService/DBUpdate", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *hostServiceClient) DBDelete(ctx context.Context, in *DBDeleteRequest, opts ...grpc.CallOption) (*DBDeleteResponse, error) {
	out := new(DBDeleteResponse)
	err := c.cc.Invoke(ctx, "/plugin.HostService/DBDelete", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *hostServiceClient) CacheGet(ctx context.Context, in *CacheGetRequest, opts ...grpc.CallOption) (*CacheGetResponse, error) {
	out := new(CacheGetResponse)
	err := c.cc.Invoke(ctx, "/plugin.HostService/CacheGet", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *hostServiceClient) CacheSet(ctx context.Context, in *CacheSetRequest, opts ...grpc.CallOption) (*CacheSetResponse, error) {
	out := new(CacheSetResponse)
	err := c.cc.Invoke(ctx, "/plugin.HostService/CacheSet", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *hostServiceClient) GetConfig(ctx context.Context, in *GetConfigRequest, opts ...grpc.CallOption) (*GetConfigResponse, error) {
	out := new(GetConfigResponse)
	err := c.cc.Invoke(ctx, "/plugin.HostService/GetConfig", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *hostServiceClient) Log(ctx context.Context, in *LogRequest, opts ...grpc.CallOption) (*LogResponse, error) {
	out := new(LogResponse)
	err := c.cc.Invoke(ctx, "/plugin.HostService/Log", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}
