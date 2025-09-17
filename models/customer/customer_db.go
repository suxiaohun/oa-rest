package customer

import (
	"github.com/lib/pq"
)

// DBCustomer 用于数据库操作的结构体
type DBCustomer struct {
	Id     int64          `xorm:"pk autoincr notnull" json:"id"`
	Name   string         `xorm:"varchar(64) notnull" json:"name"`
	Number string         `xorm:"varchar(64) notnull unique" json:"number"`
	Tags   pq.StringArray `xorm:"'_text'" json:"tags"`
}

// ToProto 转换为Protocol Buffer格式
func (db *DBCustomer) ToProto() *Customer {
	return &Customer{
		Id:     db.Id,
		Name:   db.Name,
		Number: db.Number,
		Tags:   []string(db.Tags),
	}
}

// FromProto 从Protocol Buffer格式转换
func (db *DBCustomer) FromProto(proto *Customer) {
	db.Id = proto.Id
	db.Name = proto.Name
	db.Number = proto.Number
	db.Tags = pq.StringArray(proto.Tags)
}
