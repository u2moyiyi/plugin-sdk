package sdk

import (
	"context"
	"fmt"
	"strconv"

	pluginproto "github.com/u2moyiyi/plugin-sdk/proto"
)

// dbProxyClient 数据库代理客户端，通过 gRPC 调用主程序的数据库服务
type dbProxyClient struct {
	client   pluginproto.HostServiceClient
	pluginID string
}

// NewDBProxy 创建数据库代理
func NewDBProxy(client pluginproto.HostServiceClient, pluginID string) DBProxy {
	return &dbProxyClient{client: client, pluginID: pluginID}
}

func (d *dbProxyClient) Exec(ctx context.Context, sql, table string, args ...interface{}) (int64, int64, error) {
	req := &pluginproto.DBExecRequest{
		Sql:      sql,
		Table:    table,
		PluginId: d.pluginID,
		Args:     toStringSlice(args),
	}
	resp, err := d.client.DBExec(ctx, req)
	if err != nil {
		return 0, 0, err
	}
	if resp.Error != "" {
		return 0, 0, fmt.Errorf("%s", resp.Error)
	}
	return resp.RowsAffected, resp.LastInsertId, nil
}

func (d *dbProxyClient) Query(ctx context.Context, sql, table string, args ...interface{}) ([]map[string]string, error) {
	req := &pluginproto.DBQueryRequest{
		Sql:      sql,
		Table:    table,
		PluginId: d.pluginID,
		Args:     toStringSlice(args),
	}
	resp, err := d.client.DBQuery(ctx, req)
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("%s", resp.Error)
	}

	var result []map[string]string
	for _, row := range resp.Rows {
		result = append(result, row.Values)
	}
	return result, nil
}

func (d *dbProxyClient) QueryOne(ctx context.Context, sql, table string, args ...interface{}) (map[string]string, error) {
	req := &pluginproto.DBQueryOneRequest{
		Sql:      sql,
		Table:    table,
		PluginId: d.pluginID,
		Args:     toStringSlice(args),
	}
	resp, err := d.client.DBQueryOne(ctx, req)
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	if resp.Row == nil {
		return nil, fmt.Errorf("no row found")
	}
	return resp.Row.Values, nil
}

func (d *dbProxyClient) Insert(ctx context.Context, table string, data map[string]interface{}) (int64, error) {
	req := &pluginproto.DBInsertRequest{
		Table:    table,
		PluginId: d.pluginID,
		Data:     toStringMap(data),
	}
	resp, err := d.client.DBInsert(ctx, req)
	if err != nil {
		return 0, err
	}
	if resp.Error != "" {
		return 0, fmt.Errorf("%s", resp.Error)
	}
	return resp.LastInsertId, nil
}

func (d *dbProxyClient) Update(ctx context.Context, sql, table string, args ...interface{}) (int64, error) {
	req := &pluginproto.DBUpdateRequest{
		Sql:      sql,
		Table:    table,
		PluginId: d.pluginID,
		Args:     toStringSlice(args),
	}
	resp, err := d.client.DBUpdate(ctx, req)
	if err != nil {
		return 0, err
	}
	if resp.Error != "" {
		return 0, fmt.Errorf("%s", resp.Error)
	}
	return resp.RowsAffected, nil
}

func (d *dbProxyClient) Delete(ctx context.Context, sql, table string, args ...interface{}) (int64, error) {
	req := &pluginproto.DBDeleteRequest{
		Sql:      sql,
		Table:    table,
		PluginId: d.pluginID,
		Args:     toStringSlice(args),
	}
	resp, err := d.client.DBDelete(ctx, req)
	if err != nil {
		return 0, err
	}
	if resp.Error != "" {
		return 0, fmt.Errorf("%s", resp.Error)
	}
	return resp.RowsAffected, nil
}

// ================ 缓存代理 ================

// cacheProxyClient 缓存代理客户端
type cacheProxyClient struct {
	client   pluginproto.HostServiceClient
	pluginID string
}

// NewCacheProxy 创建缓存代理
func NewCacheProxy(client pluginproto.HostServiceClient, pluginID string) CacheProxy {
	return &cacheProxyClient{client: client, pluginID: pluginID}
}

func (c *cacheProxyClient) Get(ctx context.Context, key string) (string, bool, error) {
	resp, err := c.client.CacheGet(ctx, &pluginproto.CacheGetRequest{
		Key:      key,
		PluginId: c.pluginID,
	})
	if err != nil {
		return "", false, err
	}
	return resp.Value, resp.Found, nil
}

func (c *cacheProxyClient) Set(ctx context.Context, key, value string, ttlSec int64) error {
	_, err := c.client.CacheSet(ctx, &pluginproto.CacheSetRequest{
		Key:      key,
		Value:    value,
		TtlSec:   ttlSec,
		PluginId: c.pluginID,
	})
	return err
}

// ================ 工具函数 ================

func toStringSlice(args []interface{}) []string {
	result := make([]string, len(args))
	for i, arg := range args {
		result[i] = fmt.Sprintf("%v", arg)
	}
	return result
}

func toStringMap(data map[string]interface{}) map[string]string {
	result := make(map[string]string, len(data))
	for k, v := range data {
		switch val := v.(type) {
		case string:
			result[k] = val
		case int, int8, int16, int32, int64:
			result[k] = fmt.Sprintf("%d", val)
		case float32, float64:
			result[k] = strconv.FormatFloat(val.(float64), 'f', -1, 64)
		case bool:
			result[k] = strconv.FormatBool(val)
		default:
			result[k] = fmt.Sprintf("%v", val)
		}
	}
	return result
}
