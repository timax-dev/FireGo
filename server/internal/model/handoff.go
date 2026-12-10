package model

// TenantHandoffTicket 是一次性跳转票据的服务端快照，不含任何密码或客户 Token。
type TenantHandoffTicket struct {
	TenantId         int64  `json:"tenantId"`
	TenantName       string `json:"tenantName"`
	MemberId         int64  `json:"memberId"`
	ImpersonatedBy   int64  `json:"impersonatedBy"`
	ImpersonatorName string `json:"impersonatorName"`
	Mode             string `json:"mode"`
}
