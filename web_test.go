package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wiiiiill/go-web/gin"
	"github.com/stretchr/testify/assert"
)

// performRequest 用于测试 web App 的辅助函数
func performRequest(app *App, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	return w
}

// TestCreateApp 测试 CreateApp 函数
func TestCreateApp(t *testing.T) {
	app := CreateApp()
	assert.NotNil(t, app)
	assert.NotNil(t, app.Engine)
}

// TestMakeContext 测试 MakeContext 函数
func TestMakeContext(t *testing.T) {
	ginCtx := &gin.Context{}
	ctx := MakeContext(ginCtx)

	assert.NotNil(t, ctx)
	assert.Equal(t, uint64(0), ctx.UserID)
	assert.Equal(t, ginCtx, ctx.Context)
}

// TestSetMode 测试 SetMode 函数
func TestSetMode(t *testing.T) {
	// 保存原始模式
	originalMode := gin.Mode()
	defer gin.SetMode(originalMode)

	// 测试设置 release 模式
	SetMode(ReleaseMode)
	assert.Equal(t, gin.ReleaseMode, gin.Mode())

	// 测试设置 debug 模式
	SetMode(DebugMode)
	assert.Equal(t, gin.DebugMode, gin.Mode())
}

// TestAppPOST 测试 POST 方法
func TestAppPOST(t *testing.T) {
	app := CreateApp()
	called := false

	app.POST("/test", func(ctx *Context) (Data, error) {
		called = true
		assert.NotNil(t, ctx)
		assert.NotNil(t, ctx.Context)
		return nil, nil
	})

	w := performRequest(app, http.MethodPost, "/test")
	assert.True(t, called)
	assert.Equal(t, http.StatusOK, w.Code)
}

// TestAppGET 测试 GET 方法
func TestAppGET(t *testing.T) {
	app := CreateApp()
	called := false

	app.GET("/test", func(ctx *Context) (Data, error) {
		called = true
		assert.NotNil(t, ctx)
		assert.NotNil(t, ctx.Context)
		return nil, nil
	})

	w := performRequest(app, http.MethodGet, "/test")
	assert.True(t, called)
	assert.Equal(t, http.StatusOK, w.Code)
}

// TestAppDELETE 测试 DELETE 方法
func TestAppDELETE(t *testing.T) {
	app := CreateApp()
	called := false

	app.DELETE("/test", func(ctx *Context) (Data, error) {
		called = true
		assert.NotNil(t, ctx)
		assert.NotNil(t, ctx.Context)
		return nil, nil
	})

	w := performRequest(app, http.MethodDelete, "/test")
	assert.True(t, called)
	assert.Equal(t, http.StatusOK, w.Code)
}

// TestAppPATCH 测试 PATCH 方法
func TestAppPATCH(t *testing.T) {
	app := CreateApp()
	called := false

	app.PATCH("/test", func(ctx *Context) (Data, error) {
		called = true
		assert.NotNil(t, ctx)
		assert.NotNil(t, ctx.Context)
		return nil, nil
	})

	w := performRequest(app, http.MethodPatch, "/test")
	assert.True(t, called)
	assert.Equal(t, http.StatusOK, w.Code)
}

// TestAppPUT 测试 PUT 方法
func TestAppPUT(t *testing.T) {
	app := CreateApp()
	called := false

	app.PUT("/test", func(ctx *Context) (Data, error) {
		called = true
		assert.NotNil(t, ctx)
		assert.NotNil(t, ctx.Context)
		return nil, nil
	})

	w := performRequest(app, http.MethodPut, "/test")
	assert.True(t, called)
	assert.Equal(t, http.StatusOK, w.Code)
}

// TestAppOPTIONS 测试 OPTIONS 方法
func TestAppOPTIONS(t *testing.T) {
	app := CreateApp()
	called := false

	app.OPTIONS("/test", func(ctx *Context) (Data, error) {
		called = true
		assert.NotNil(t, ctx)
		assert.NotNil(t, ctx.Context)
		return nil, nil
	})

	w := performRequest(app, http.MethodOptions, "/test")
	assert.True(t, called)
	assert.Equal(t, http.StatusOK, w.Code)
}

// TestAppHEAD 测试 HEAD 方法
func TestAppHEAD(t *testing.T) {
	app := CreateApp()
	called := false

	app.HEAD("/test", func(ctx *Context) (Data, error) {
		called = true
		assert.NotNil(t, ctx)
		assert.NotNil(t, ctx.Context)
		return nil, nil
	})

	w := performRequest(app, http.MethodHead, "/test")
	assert.True(t, called)
	assert.Equal(t, http.StatusOK, w.Code)
}

// TestAppMethodNotFound 测试不存在的路由
func TestAppMethodNotFound(t *testing.T) {
	app := CreateApp()

	app.GET("/test", func(ctx *Context) (Data, error) {
		return nil, nil
	})

	// 测试 POST 到 GET 路由应该返回 404
	w := performRequest(app, http.MethodPost, "/test")
	assert.Equal(t, http.StatusNotFound, w.Code)

	// 测试不存在的路径
	w = performRequest(app, http.MethodGet, "/notfound")
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// TestAppCallbackWithData 测试回调函数返回数据
func TestAppCallbackWithData(t *testing.T) {
	app := CreateApp()
	expectedData := map[string]string{"message": "success"}

	app.GET("/data", func(ctx *Context) (Data, error) {
		return expectedData, nil
	})

	w := performRequest(app, http.MethodGet, "/data")
	assert.Equal(t, http.StatusOK, w.Code)
}

// TestAppMultipleRoutes 测试多个路由
func TestAppMultipleRoutes(t *testing.T) {
	app := CreateApp()
	getCalled := false
	postCalled := false

	app.GET("/api/users", func(ctx *Context) (Data, error) {
		getCalled = true
		return nil, nil
	})

	app.POST("/api/users", func(ctx *Context) (Data, error) {
		postCalled = true
		return nil, nil
	})

	w1 := performRequest(app, http.MethodGet, "/api/users")
	assert.True(t, getCalled)
	assert.Equal(t, http.StatusOK, w1.Code)

	w2 := performRequest(app, http.MethodPost, "/api/users")
	assert.True(t, postCalled)
	assert.Equal(t, http.StatusOK, w2.Code)
}

// TestContextUserID 测试 Context 的 UserID 字段
func TestContextUserID(t *testing.T) {
	ginCtx := &gin.Context{}
	ctx := MakeContext(ginCtx)

	// 初始 UserID 应该为 0
	assert.Equal(t, uint64(0), ctx.UserID)

	// 可以设置 UserID
	ctx.UserID = 12345
	assert.Equal(t, uint64(12345), ctx.UserID)
}
