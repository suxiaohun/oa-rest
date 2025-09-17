package cc

import (
	log "github.com/sirupsen/logrus"
	"oa-rest/common"
)

func (s *CallRecord) GetHistoryRecords() ([]*CallRecord, error) {
	var records []*CallRecord
	err := common.DB.Where("from_number=?", s.FromNumber).OrderBy("id desc").Limit(6).Find(&records)
	records = records[1:]
	if err != nil {
		log.Printf("Get history %s failed: %v", "callrecord", err)
	}
	return records, err
}

func (s *CallRecord) AutoGenerate() error {
	_, err := common.DB.Insert(s)
	if err != nil {
		log.Printf("auto generate call record failed: %v", err)
		return err
	}
	return nil
}

func (s *CallRecord) Update(msgType string) error {

	var record CallRecord
	_, err := common.DB.Where("uid=?", s.Uid).Get(&record)
	if err != nil {
		log.Printf("get call record failed: %v", err)
		return err
	}

	switch msgType {
	case "calling":
		// 接听更新开始时间
		record.StartTime = s.StartTime
		_, err = common.DB.ID(record.Id).Cols("start_time").Update(&record)
		if err != nil {
			log.Printf("Update call record failed: %v", err)
			return err
		}
	case "emotion":
		// 情绪分析更新结果（每次覆盖）
		record.Emotion = s.Emotion
		record.EmotionScore = s.EmotionScore
		_, err = common.DB.ID(record.Id).Cols("emotion", "emotion_score").Update(&record)
		if err != nil {
			log.Printf("Update call record failed: %v", err)
			return err
		}

	case "keywords":
		log.Printf("=====keywords==1===")
		log.Println(s.Keywords)
		log.Println(s.Summary)
		// 实时检测更新关键词和摘要（追加）
		record.Keywords = append(record.Keywords, s.Keywords...)
		record.Summary = append(record.Summary, s.Summary...)
		log.Printf("=====keywords==1.1===")
		log.Println(record.Keywords)
		log.Println(record.Summary)

		_, err = common.DB.ID(record.Id).Cols("keywords", "summary").Update(&record)
		if err != nil {
			log.Printf("Update call record failed: %v", err)
			return err
		}
		log.Printf("=====keywords==2===")

	case "hangup":
		// 挂断更新结束时间、持续时间、完整的录音转文字
		record.EndTime = s.EndTime
		record.Duration = s.Duration
		_, err = common.DB.ID(record.Id).Cols("end_time", "duration", "content").Update(&record)
		if err != nil {
			log.Printf("Update call record failed: %v", err)
			return err
		}

	}

	return nil
}
