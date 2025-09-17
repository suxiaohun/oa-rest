/*
此模块用于CTI系统集成，需实现以下功能：
1.来电信号（来电号码、归属地）
2.挂断信号（通知前端，自动提交工单，也支持手动提交）
3.数据流转录音
  - 分片段
  - 完整
*/
package cti

type wsMessage struct {
	Type string         `json:"type"`
	Data map[string]any `json:"data"`
}
