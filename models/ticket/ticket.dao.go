package ticket

import (
	"oa-rest/common"
)

func (s *Ticket) AddTicketNew() error {
	_, err := common.DB.Insert(s)
	//common.DB.Exec("update ticket set content=? where id = ? ", "new content",s.Id)
	if err != nil {
		return err
	}
	return nil
}

func (s *Ticket) Get() (bool, error) {
	return common.DB.ID(s.Id).Get(s)
}

func (s *Ticket) UpdTicketNew() error {
	_, err := common.DB.ID(s.Id).Update(s)
	if err != nil {
		return err
	}
	return nil
}
