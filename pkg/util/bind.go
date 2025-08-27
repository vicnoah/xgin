package util

import (
	"reflect"
	"strconv"
	"strings"
)

// BindGRPC gin框架参数绑定到grpc
// 优先采用json进行绑定,然后会读取url中的path及query参数进行绑定(使用的都是json的tag)
func BindGRPC(ctx *WrappedContext, obj any) error {
	if err := ctx.BindJSON(obj); err != nil {
		return err
	}

	// 获取结构体的类型
	structType := reflect.TypeOf(obj).Elem()

	// 获取结构体的值
	structValue := reflect.ValueOf(obj).Elem()

	// 遍历结构体的字段
	for i := 0; i < structType.NumField(); i++ {
		field := structType.Field(i)
		tagName := field.Tag.Get("json")
		if tagName == "" {
			continue
		}
		tagName = strings.Split(tagName, ",")[0]
		fieldValue := structValue.FieldByName(field.Name)
		if !fieldValue.IsZero() {
			continue
		}
		value := ctx.Param(tagName)
		if value == "" {
			value, _ = ctx.GetQuery(tagName)
		}
		if value == "" {
			continue
		}
		switch fieldValue.Kind() {
		case reflect.String:
			fieldValue.SetString(value)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			intValue, _ := strconv.ParseInt(value, 10, 64)
			fieldValue.SetInt(intValue)
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			uintValue, _ := strconv.ParseUint(value, 10, 64)
			fieldValue.SetUint(uintValue)
		case reflect.Float32, reflect.Float64:
			floatValue, _ := strconv.ParseFloat(value, 64)
			fieldValue.SetFloat(floatValue)
		case reflect.Bool:
			boolValue, _ := strconv.ParseBool(value)
			fieldValue.SetBool(boolValue)
		default:
		}
	}

	return nil
}
