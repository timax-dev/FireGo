// Package modules 统一承载生产运行期注册的业务模块。
//
// 新增模块时在此目录新建 <moduleName>.go，添加一行匿名导入：
//   import _ "hotgo/addons/<moduleName>"
//
// 说明：示例模块 hgexample 已从运行期摘除，仅保留为多租户与模块中心回归测试夹具。
package modules
