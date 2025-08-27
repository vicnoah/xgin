package util

import (
	"bytes"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gotomicro/ego/core/eerrors"
	"github.com/vicnoah/xgin/internal/ecode"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// wrapGinResponse indicates whether the response should be wrapped in a standardized format.
// If true, the response will be wrapped with code, message, and data fields.
// If false, the response will be sent as is without any additional wrapping.
var wrapGinResponse bool = true

// useProtoNames enables the use of protobuf names for JSON serialization.
var useProtoNames bool = false

// DisableGinResponseWrapping disables the wrapping of the response in a standardized format.
// When disabled, the response will be sent as is without any additional wrapping.
func DisableGinResponseWrapping() {
	wrapGinResponse = false
}

// EnableUseProtoNames enables the use of protobuf names for JSON serialization.
func EnableUseProtoNames() {
	useProtoNames = true
}

// NewContext creates a new WrappedContext using the provided gin.Context.
// It wraps the gin.Context and provides additional methods for handling URL parameters,
// query parameters, and JSON serialization/deserialization using protocol buffers.
func NewContext(ctx *gin.Context) *WrappedContext {
	return &WrappedContext{ctx: ctx}
}

// WrappedContext is a custom context wrapper for gin.Context.
// It provides additional methods for handling URL parameters, query parameters,
// and JSON serialization/deserialization using protocol buffers.
type WrappedContext struct {
	ctx *gin.Context
}

// Param returns the value of the URL param.
// It is a shortcut for c.Params.ByName(key)
//
//	router.GET("/user/:id", func(c *gin.Context) {
//	    // a GET request to /user/john
//	    id := c.Param("id") // id == "/john"
//	    // a GET request to /user/john/
//	    id := c.Param("id") // id == "/john/"
//	})
func (c *WrappedContext) Param(key string) string {
	return c.ctx.Param(key)
}

// GetQuery is like Query(), it returns the keyed url query value
// if it exists `(value, true)` (even when the value is an empty string),
// otherwise it returns `("", false)`.
// It is shortcut for `c.Request.URL.Query().Get(key)`
//
//	GET /?name=Manu&lastname=
//	("Manu", true) == c.GetQuery("name")
//	("", false) == c.GetQuery("id")
//	("", true) == c.GetQuery("lastname")
func (c *WrappedContext) GetQuery(key string) (string, bool) {
	if values, ok := c.ctx.GetQueryArray(key); ok {
		return values[0], ok
	}
	return "", false
}

// BindJSON binds the JSON payload from the request body to the provided object.
// It reads the request body and uses protojson.UnmarshalOptions to deserialize the JSON data.
// The object argument must be a pointer to a protocol buffer message.
// Returns an error if the body cannot be read or if the JSON data cannot be unmarshaled.
func (c *WrappedContext) BindJSON(obj interface{}) error {
	body := &bytes.Buffer{}
	_, err := body.ReadFrom(c.ctx.Request.Body)
	if err != nil {
		return err
	}

	if body.Len() == 0 {
		return nil
	}

	unmarshaler := protojson.UnmarshalOptions{
		AllowPartial:   true,
		DiscardUnknown: true,
	}
	pb, ok := obj.(proto.Message)
	if !ok {
		return errors.New("obj must be a pointer to a protocol buffer message")
	}

	return unmarshaler.Unmarshal(body.Bytes(), pb)
}

// BindJSON binds the JSON payload from the request body to the provided object.
// It reads the request body and uses protojson.UnmarshalOptions to deserialize the JSON data.
// The object argument must be a pointer to a protocol buffer message.
// Returns an error if the body cannot be read or if the JSON data cannot be unmarshaled.
//
// Example:
//
//	var req MyRequest
//	if err := c.BindJSON(&req); err != nil {
//	  // handle error
//	}
func (c *WrappedContext) JSON(code int, obj interface{}) {
	marshaler := protojson.MarshalOptions{
		AllowPartial:    true,
		EmitUnpopulated: true,
		UseProtoNames:   useProtoNames,
	}

	pb, ok := obj.(proto.Message)
	if !ok {
		return
	}

	data, err := marshaler.Marshal(pb)
	if err != nil {
		c.ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	if wrapGinResponse {
		c.ctx.JSON(code, gin.H{"code": 0, "message": "", "data": string(data)})
	}

	c.ctx.Header("Content-Type", "application/json")
	c.ctx.Status(code)
	c.ctx.Writer.Write(data)
}

// JSONErr is a method that serializes an error as JSON and sends it as the response.
// It takes an error object as input and converts it to an *eerrors.EgoError using the eerrors.FromError function.
// Then it calls the JSON method with the HTTP status code obtained from the egoErrToHTTPStatusCode method and the egoErr object.
//
// Example:
//
//	err := SomeFunction()
//	if err != nil {
//		c.JSONErr(err)
//	}
func (c *WrappedContext) JSONErr(err error) {
	gErr := eerrors.FromError(err)

	c.JSON(c.egoErrToHTTPStatusCode(gErr), gErr)
}

// egoErrToHTTPStatusCode is a method that converts a gRPC error code to the corresponding HTTP status code.
// It takes an *eerrors.EgoError object as input and extracts the gRPC error code from it.
// Then it calls the ecode.GrpcToHTTPStatusCode function with the gRPC error code to get the HTTP status code.
// The HTTP status code is returned as an integer.
//
// Example:
//
//	code := c.egoErrToHTTPStatusCode(egoErr)
//	c.ctx.Status(code)
func (c *WrappedContext) egoErrToHTTPStatusCode(egoErr *eerrors.EgoError) int {
	return ecode.GrpcToHTTPStatusCode(codes.Code(egoErr.Code))
}
