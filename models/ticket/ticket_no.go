package ticket

import (
	"fmt"
	"oa-rest/common"
	"sync"
	"time"
)

var (
	sequenceMutex sync.Mutex
)

// GenerateTicketNo 生成工单编号
// 规则：TK + 年月日 + 4位序号，示例：TK202509050001
func GenerateTicketNo() (string, error) {
	sequenceMutex.Lock()
	defer sequenceMutex.Unlock()

	// 获取当前日期
	now := time.Now()
	dateStr := now.Format("20060102")

	// 查询今天最大的序号
	var maxNo string
	sql := "SELECT no FROM ticket WHERE no LIKE ? ORDER BY no DESC LIMIT 1"
	_, err := common.DB.Get(&maxNo, sql, "TK"+dateStr+"%")
	if err != nil {
		// 如果表不存在，先创建表
		if fmt.Sprintf("%v", err) == "Table not found" {
			err = createTicketTable()
			if err != nil {
				return "", fmt.Errorf("创建ticket表失败: %v", err)
			}
		} else {
			return "", fmt.Errorf("查询工单编号失败: %v", err)
		}
	}

	var sequence int = 1
	if maxNo != "" {
		// 从编号中提取序号部分（最后4位）
		if len(maxNo) >= 12 {
			seqStr := maxNo[8:12]
			_, err := fmt.Sscanf(seqStr, "%04d", &sequence)
			if err == nil {
				sequence++
			}
		}
	}

	// 生成新编号
	ticketNo := fmt.Sprintf("TK%s%04d", dateStr, sequence)

	return ticketNo, nil
}

// createTicketTable 创建ticket表
func createTicketTable() error {
	_, err := common.DB.Exec(`
		CREATE TABLE IF NOT EXISTS ticket (
			id SERIAL PRIMARY KEY,
			title VARCHAR(64) NOT NULL,
			tags TEXT[],
			content TEXT,
			cc_id INTEGER NOT NULL,
			no VARCHAR(32) NOT NULL UNIQUE,
			create_time TIMESTAMP NOT NULL DEFAULT NOW(),
			update_time TIMESTAMP NOT NULL DEFAULT NOW()
		)
	`)
	return err
}
