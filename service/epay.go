package service

import (
	"github.com/asjfoajs/new-api-learning/setting/operation_setting"
	"github.com/asjfoajs/new-api-learning/setting/system_setting"
)

func GetCallbackAddress() string {
	if operation_setting.CustomCallbackAddress == "" {
		return system_setting.ServerAddress
	}
	return operation_setting.CustomCallbackAddress
}
