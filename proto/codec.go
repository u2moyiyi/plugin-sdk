package proto

import (
	"encoding/json"

	"google.golang.org/grpc/encoding"
	_ "google.golang.org/grpc/encoding/proto" // 确保先注册默认 codec
)

// jsonCodec 用 JSON 编码替代 protobuf 反射编码
type jsonCodec struct{}

func (c *jsonCodec) Name() string                           { return "proto" }
func (c *jsonCodec) Marshal(v interface{}) ([]byte, error)  { return json.Marshal(v) }
func (c *jsonCodec) Unmarshal(data []byte, v interface{}) error { return json.Unmarshal(data, v) }

func init() {
	encoding.RegisterCodec(&jsonCodec{})
}
