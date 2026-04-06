package service

type SystemService struct {
	config Config
}

func NewSystemService(config Config) *SystemService {
	return &SystemService{config: config}
}

func (s *SystemService) GetConfig() map[string]interface{} {
	return map[string]interface{}{
		"service_phone":     "400-000-0000",
		"order_timeout_min": 30,
		"currency":          "CNY",
	}
}

func (s *SystemService) GetBanners() []map[string]interface{} {
	return []map[string]interface{}{
		{"id": 1, "title": "新人首单减免", "image": "/uploads/banner1.png", "link": ""},
		{"id": 2, "title": "夜间加急服务", "image": "/uploads/banner2.png", "link": ""},
	}
}

func (s *SystemService) GetVersion() map[string]string {
	return map[string]string{
		"version":       "1.0.0",
		"min_supported": "1.0.0",
	}
}

func (s *SystemService) GetUploadToken() map[string]interface{} {
	return map[string]interface{}{
		"token":         "local-upload-token",
		"expire_in_sec": 3600,
	}
}

func (s *SystemService) GetUploadDir() string {
	return s.config.UploadDir
}
