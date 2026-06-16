package model

// โครงสร้างมาตรฐานสำหรับ Error
type ErrorResponse struct {
	Success     bool        `json:"success"`
	ErrorCode   string      `json:"error_code"`
	Message     string      `json:"message"`
	Status_Code int         `json:"Status_Code"`
	Details     interface{} `json:"details,omitempty"` // omitempty คือถ้าไม่มีข้อมูลจะไม่แสดงฟิลด์นี้
}

// โครงสร้างมาตรฐานสำหรับ Success (เพื่อความสม่ำเสมอ)
type SuccessResponse struct {
	Success     bool `json:"success"`
	Status_Code int  `json:"Status_Code"`

	Data interface{} `json:"data"`
}
