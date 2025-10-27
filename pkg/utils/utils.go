package utils

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"sync/atomic"

	"go.uber.org/zap"
)

var SortCounter int64 = -1

func InitSortCounter(counter int64) {
	atomic.StoreInt64(&SortCounter, counter)
}

func GetNextSortNum() int64 {
	return atomic.AddInt64(&SortCounter, 1)
}

// LogError logs an error using zap logger if available, otherwise prints.
func LogError(logger *zap.Logger, err error, msg string, fields ...zap.Field) {
	if logger != nil {
		if err != nil {
			logger.Error(msg+": "+err.Error(), fields...)
			return
		}
		logger.Error(msg, fields...)
		return
	}
	if err != nil {
		fmt.Println(msg + ": " + err.Error())
		return
	}
	fmt.Println(msg)
}

// HandleRecovery logs panic and stack.
func HandleRecovery(logger *zap.Logger, recovered interface{}, msg string) {
	if logger != nil {
		logger.Error(msg, zap.Any("panic", recovered), zap.String("stack", string(debug.Stack())))
		return
	}
	fmt.Println(msg)
	fmt.Println(recovered)
	fmt.Println(string(debug.Stack()))
}

// GetReqMeta collects basic metadata from an HTTP request.
func GetReqMeta(r *http.Request) map[string]string {
	m := map[string]string{}
	if r == nil {
		return m
	}
	m["host"] = r.Host
	m["method"] = r.Method
	m["url"] = r.URL.String()
	m["proto"] = r.Proto
	return m
}
