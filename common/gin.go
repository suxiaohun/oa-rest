package common

import (
	"errors"
	"fmt"
	"strconv"
)

func GetInt64(value string) (int64, error) {
	if value == "" {
		return 0, errors.New("id不能为空")
	}

	val, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, errors.New(fmt.Sprintf("id转换失败：%s", err.Error()))
	}
	if val == 0 {
		return 0, errors.New("id不能为空")
	}
	return val, nil
}
