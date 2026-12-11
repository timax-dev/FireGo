// Package consts
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2025 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package consts

// VersionApp 本平台版本号（FireGo）。
//
// FireGo 使用独立版本线，不沿用上游 HotGo 的编号：
// 继续用上游号会让「这是某个项目的 fork」成为长期印象，也无法体现自有发版节奏。
// 上游基线版本单独记录在 README「二次开发基线」中，与本版本号是两回事。
//
// 版本线说明：
//   - v1.0.0 品牌首版（FireGo 更名）；
//   - v2.x   二开阶段，沿用上游 2.x 编号（最高到 v2.20.1），该段编号已冻结；
//   - v3.0.0 起为品牌自主发版线：因 2.x 已被二开阶段占用，品牌线自 1.0.0 之后
//     直接进入 3.0，避免与历史 2.x 标签冲突。git 分支 v2.0 保留为历史标记。
const (
	VersionApp = "3.3.0"
)
