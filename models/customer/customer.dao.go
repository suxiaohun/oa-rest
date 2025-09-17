package customer

import (
	"context"
	"encoding/json"
)

// GetByPhone 根据手机号查询客户
func (dao *CustomerDAO) GetByPhone(phone string) (*Customer, error) {
	var record DBCustomer
	has, err := dao.engine.Where("number = ?", phone).Get(&record)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil // 客户不存在，返回nil而不是错误
	}
	return record.ToProto(), nil
}

// GetAll 获取所有客户（使用DBCustomer处理数组字段）
func (dao *CustomerDAO) GetAllDB(ctx context.Context) ([]*Customer, error) {
	var records []DBCustomer
	err := dao.engine.Find(&records)
	if err != nil {
		return nil, err
	}

	// 转换为Protocol Buffer格式
	result := make([]*Customer, len(records))
	for i, record := range records {
		result[i] = record.ToProto()
	}
	return result, nil
}

// GetAllWithJSON 使用SQL查询获取客户并正确处理JSON序列化
func (dao *CustomerDAO) GetAllWithJSON(ctx context.Context) ([]*Customer, error) {
	var results []struct {
		Id     int64
		Name   string
		Number string
		Tags   string // 先作为字符串获取
	}

	// 使用SQL查询，将数组转换为JSON字符串
	err := dao.engine.SQL("SELECT id, name, number, array_to_json(tags) as tags FROM customer").Find(&results)
	if err != nil {
		return nil, err
	}

	// 转换为Customer结构
	customers := make([]*Customer, len(results))
	for i, result := range results {
		customers[i] = &Customer{
			Id:     result.Id,
			Name:   result.Name,
			Number: result.Number,
		}

		// 手动解析JSON数组
		if result.Tags != "null" && result.Tags != "" {
			var tags []string
			if err := json.Unmarshal([]byte(result.Tags), &tags); err == nil {
				customers[i].Tags = tags
			}
		}
	}

	return customers, nil
}
