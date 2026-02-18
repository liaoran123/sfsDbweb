package web

import (
	"net/http"
)

// getStaticFS 返回静态文件的文件系统
func getStaticFS() http.FileSystem {
	// 直接使用磁盘文件系统，不嵌入静态文件
	return http.Dir("./web/static")
}
