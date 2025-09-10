package handlers

import (
    "context"
    "errors"
    "net/http"

    "connectrpc.com/connect"
    "kvserver/internal/kv"
)

// SetRequest 定义 Set 请求体
type SetRequest struct {
    Key   string `json:"key"`
    Value string `json:"value"`
}

// SetResponse 定义 Set 响应体
type SetResponse struct {
    Ok bool `json:"ok"`
}

// GetRequest 定义 Get 请求体
type GetRequest struct {
    Key string `json:"key"`
}

// GetResponse 定义 Get 响应体
type GetResponse struct {
    Found bool   `json:"found"`
    Value string `json:"value,omitempty"`
    Error string `json:"error,omitempty"`
}

const (
    // Connect 风格的默认路径：/package.Service/Method
    setPath = "/kv.KVService/Set"
    getPath = "/kv.KVService/Get"
)

// NewSetHandler 返回 Set 方法的路径与处理器。
func NewSetHandler(store *kv.KVStore) (string, http.Handler) {
    h := connect.NewUnaryHandler[SetRequest, SetResponse](
        setPath,
        func(ctx context.Context, req *connect.Request[SetRequest]) (*connect.Response[SetResponse], error) {
            if req.Msg.Key == "" {
                // 简单的参数校验
                return connect.NewResponse(&SetResponse{Ok: false}), connect.NewError(connect.CodeInvalidArgument, errors.New("key is empty"))
            }
            store.Set(req.Msg.Key, req.Msg.Value)
            return connect.NewResponse(&SetResponse{Ok: true}), nil
        },
    )
    return setPath, h
}

// NewGetHandler 返回 Get 方法的路径与处理器。
func NewGetHandler(store *kv.KVStore) (string, http.Handler) {
    h := connect.NewUnaryHandler[GetRequest, GetResponse](
        getPath,
        func(ctx context.Context, req *connect.Request[GetRequest]) (*connect.Response[GetResponse], error) {
            if req.Msg.Key == "" {
                return connect.NewResponse(&GetResponse{Found: false, Error: "key is empty"}), connect.NewError(connect.CodeInvalidArgument, errors.New("key is empty"))
            }
            if v, ok := store.Get(req.Msg.Key); ok {
                return connect.NewResponse(&GetResponse{Found: true, Value: v}), nil
            }
            return connect.NewResponse(&GetResponse{Found: false, Error: "not found"}), nil
        },
    )
    return getPath, h
}


