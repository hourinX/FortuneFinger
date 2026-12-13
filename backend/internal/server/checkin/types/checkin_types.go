package types

type GetCheckinTemplateReq struct {
	Code string `form:"code" binding:"required,len=8,alphanum"`
}

type GetCheckinTemplateResp struct {
	Template string `json:"template"`
}

type GetCheckinStateReq struct {
	Code string `form:"code" binding:"required,len=8,alphanum"`
}

type GetCheckinStateResp struct {
	Status                string  `json:"status"`
	ServerTime            string  `json:"server_time"`
	ActivityStartTime     string  `json:"activity_start_time"`
	ActivityEndTime       string  `json:"activity_end_time"`
	ActivityEndsInSeconds int64   `json:"activity_ends_in_seconds"`
	CheckinStartTime      string  `json:"checkin_start_time"`
	CheckinEndTime        string  `json:"checkin_end_time"`
	CheckedIn             uint64  `json:"checked_in"`
	Total                 *uint64 `json:"total"`
}

type GetCheckinQRCodeReq struct {
	Code string `form:"code" binding:"required,len=8,alphanum"`
}

type GetCheckinQRCodeResp struct {
	Token        string `json:"token"`
	QRCode       string `json:"qrcode"`
	ExpiresAt    string `json:"expires_at"`
	RefreshAfter uint8  `json:"refresh_after"`
}

type CreateCheckinSessionReq struct {
	Token string `json:"token" binding:"required"`
}

type CreateCheckinSessionResp struct {
	SessionID string                   `json:"session_id"`
	ExpiresAt string                   `json:"expires_at"`
	Activity  CheckinActivityResp      `json:"activity"`
	Config    CheckinSessionConfigResp `json:"config"`
}

type SubmitCheckinReq struct {
	SessionID       string                     `json:"session_id" binding:"required"`
	Name            string                     `json:"name" binding:"required,max=100"`
	Mobile          string                     `json:"mobile" binding:"required,max=32"`
	OrgID           uint64                     `json:"org_id,string"`
	AvatarStorageID uint64                     `json:"avatar_storage_id,string"`
	Fingerprint     *CheckinFingerprintPayload `json:"fingerprint"`
}

type PrecheckCheckinReq struct {
	SessionID   string                     `json:"session_id" binding:"required"`
	Fingerprint *CheckinFingerprintPayload `json:"fingerprint"`
}

type PrecheckCheckinResp struct {
	CheckedIn bool `json:"checked_in"`
}

type CheckinFingerprintPayload struct {
	InstanceID          string   `json:"instance_id"`
	UserAgent           string   `json:"user_agent"`
	Platform            string   `json:"platform"`
	Browser             string   `json:"browser"`
	Timezone            string   `json:"timezone"`
	Languages           []string `json:"languages"`
	ScreenWidth         uint     `json:"screen_width"`
	ScreenHeight        uint     `json:"screen_height"`
	AvailWidth          uint     `json:"avail_width"`
	AvailHeight         uint     `json:"avail_height"`
	DevicePixelRatio    float64  `json:"device_pixel_ratio"`
	ColorDepth          uint8    `json:"color_depth"`
	HardwareConcurrency uint16   `json:"hardware_concurrency"`
	DeviceMemory        float64  `json:"device_memory"`
	MaxTouchPoints      uint16   `json:"max_touch_points"`
	TouchSupported      bool     `json:"touch_supported"`
	CanvasHash          string   `json:"canvas_hash"`
	WebGLVendor         string   `json:"webgl_vendor"`
	WebGLRenderer       string   `json:"webgl_renderer"`
	AudioHash           string   `json:"audio_hash"`
	ClientHints         any      `json:"client_hints"`
}

type CheckinActivityResp struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	Company       string `json:"company"`
	Description   string `json:"description"`
	EndTime       string `json:"end_time"`
	EndsInSeconds int64  `json:"ends_in_seconds"`
}

type CheckinSessionConfigResp struct {
	Mode           uint8 `json:"mode"`
	RequireName    bool  `json:"require_name"`
	RequireCompany bool  `json:"require_company"`
	AllowAvatar    bool  `json:"allow_avatar"`
	AllowMessage   bool  `json:"allow_message"`
}

type CheckinConfig struct {
	Mode           uint8               `json:"mode"`
	RequireName    bool                `json:"requireName"`
	RequireCompany bool                `json:"requireCompany"`
	AllowAvatar    bool                `json:"allowAvatar"`
	Screen         CheckinScreenConfig `json:"screen"`
}

type CheckinScreenConfig struct {
	Template string `json:"template"`
}
