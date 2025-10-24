package main

import (
	log "github.com/sirupsen/logrus"
	"oa-rest/common"
	"oa-rest/config"
	"oa-rest/models/user"
	"strings"
	"xorm.io/xorm"
)

func main() {
	config.InitEnv()
	db, err := common.ConnectDb()
	if err != nil {
		println(err)
	}

	defer db.Close()
	_, err = db.Exec("drop table if exists us_user ")
	_, err = db.Exec("drop table if exists us_user")
	_, err = db.Exec("drop table if exists us_organization")
	_, err = db.Exec("drop table if exists us_user_organization")
	if err != nil {
		log.Fatal(err)
	}

	db.Sync2(
		new(user.UsUser),
		new(user.UsRole),
		new(user.UsUserRole),
		new(user.UsMenu),
		new(user.UsRoleMenu),
		new(user.UsUserMenu),
		new(user.UsMenuAction),
		new(user.UsOrganization),
		new(user.UsUserOrganization),
	)

	initOrg(db)
	initUsers(db)
	initRelations(db)
}

func initOrg(db *xorm.Engine) {
	orgs := []user.UsOrganization{
		{Id: 1, Code: "fuhuizhang", Name: "专职副会长"},
		{Id: 2, Code: "mishuzhang", Name: "秘书长"},
		{Id: 3, Code: "fumishuzhang", Name: "副秘书长"},
		{Id: 4, Code: "zongheguanlibu", Name: "综合管理部"},
		{Id: 5, Code: "peixunbu", Name: "培训部"},
		{Id: 6, Code: "falvgongzuobu", Name: "法律工作部"},
		{Id: 7, Code: "caixiangongzuobu", Name: "财险工作部"},
		{Id: 8, Code: "shouxiangongzuobu", Name: "寿险工作部"},
		{Id: 9, Code: "yihanggongzuobu", Name: "银行工作部"},
	}
	_, err := db.Insert(&orgs)
	if err != nil {
		panic(err)
	}
}

func initUsers(db *xorm.Engine) {
	password := strings.ToUpper(common.EncodeMD5("123456"))
	users := []user.UsUser{
		{Id: 1, UserName: "admin", Password: password, Status: 1, RealName: "超级管理员", Phone: "0531-87905908"},
		{Id: 2, UserName: "001", Password: password, Status: 1, RealName: "张夫贵", Phone: "0531-87905908"},
		{Id: 3, UserName: "002", Password: password, Status: 1, RealName: "郑浩", Phone: "0531-82615276"},
		{Id: 4, UserName: "003", Password: password, Status: 1, RealName: "邢业久", Phone: "0531-87937086"},
		{Id: 5, UserName: "004", Password: password, Status: 1, RealName: "任海军", Phone: "0531-82615776"},
		{Id: 6, UserName: "005", Password: password, Status: 1, RealName: "董晓燕", Phone: "0531-87066780"},
		{Id: 7, UserName: "006", Password: password, Status: 1, RealName: "苏丹", Phone: "0531-82616389"},
		{Id: 8, UserName: "007", Password: password, Status: 1, RealName: "孙鹏然", Phone: "0531-87900318"},
		{Id: 9, UserName: "008", Password: password, Status: 1, RealName: "李叶子", Phone: "0531-87900319"},
		{Id: 10, UserName: "009", Password: password, Status: 1, RealName: "财务电脑", Phone: "0531-86922160"},
		{Id: 11, UserName: "010", Password: password, Status: 1, RealName: "孙士磊", Phone: "0531-82612078"},
		{Id: 12, UserName: "011", Password: password, Status: 1, RealName: "张兰彬", Phone: "0531-87900317"},
		{Id: 13, UserName: "012", Password: password, Status: 1, RealName: "相彬", Phone: "0531-82050822"},
		{Id: 14, UserName: "013", Password: password, Status: 1, RealName: "郭斌", Phone: "0531-87900315"},
		{Id: 15, UserName: "014", Password: password, Status: 1, RealName: "李书娥", Phone: "0531-87905920"},
		{Id: 16, UserName: "015", Password: password, Status: 1, RealName: "高毅", Phone: "0531-86922156"},
		{Id: 17, UserName: "016", Password: password, Status: 1, RealName: "徐晓辉", Phone: "0531-87930968"},
		{Id: 18, UserName: "017", Password: password, Status: 1, RealName: "谢静", Phone: "0531-82612076"},
		{Id: 19, UserName: "018", Password: password, Status: 1, RealName: "王庆华", Phone: "0531-87921356"},
		{Id: 20, UserName: "019", Password: password, Status: 1, RealName: "王栋", Phone: "0531-87622158"},
		{Id: 21, UserName: "020", Password: password, Status: 1, RealName: "袁庆霞", Phone: "0531-87937616"},
		{Id: 22, UserName: "021", Password: password, Status: 1, RealName: "于红媛", Phone: "0531-87901617"},
		{Id: 23, UserName: "022", Password: password, Status: 1, RealName: "于海芳", Phone: "0531-87900316"},
		{Id: 24, UserName: "023", Password: password, Status: 1, RealName: "朱睿", Phone: "0531-88951027"},
		{Id: 25, UserName: "024", Password: password, Status: 1, RealName: "司津瑞", Phone: "0531-87900320"},
		{Id: 26, UserName: "025", Password: password, Status: 1, RealName: "苗慧", Phone: "0531-88951160"},
		{Id: 27, UserName: "026", Password: password, Status: 1, RealName: "卢冬", Phone: "0531-88950905"},
		{Id: 28, UserName: "robot", Password: password, Status: 1, RealName: "智能机器人"},
	}
	_, err := db.Insert(&users)
	if err != nil {
		panic(err)
	}
}

func initRelations(db *xorm.Engine) {
	relations := []user.UsUserOrganization{
		{UserId: "001", OrgId: 1},
		{UserId: "002", OrgId: 2},
		{UserId: "003", OrgId: 3},
		{UserId: "004", OrgId: 3},
		{UserId: "005", OrgId: 3},
		{UserId: "005", OrgId: 4},
		{UserId: "006", OrgId: 4},
		{UserId: "007", OrgId: 4},
		{UserId: "008", OrgId: 4},
		{UserId: "009", OrgId: 4},
		{UserId: "010", OrgId: 5},
		{UserId: "011", OrgId: 5},
		{UserId: "012", OrgId: 6},
		{UserId: "013", OrgId: 6},
		{UserId: "014", OrgId: 6},
		{UserId: "015", OrgId: 6},
		{UserId: "016", OrgId: 7},
		{UserId: "017", OrgId: 7},
		{UserId: "018", OrgId: 7},
		{UserId: "019", OrgId: 7},
		{UserId: "020", OrgId: 8},
		{UserId: "021", OrgId: 8},
		{UserId: "022", OrgId: 8},
		{UserId: "023", OrgId: 9},
		{UserId: "024", OrgId: 9},
		{UserId: "025", OrgId: 9},
		{UserId: "026", OrgId: 9},
	}
	_, err := db.Insert(&relations)
	if err != nil {
		panic(err)
	}
}
