package auth

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type GenerateApiKeyResponse struct {
	commonDtos.BaseResponse
	Data GenerateApiKeyData
}

type GenerateApiKeyData struct {
	ApiKey string
}
