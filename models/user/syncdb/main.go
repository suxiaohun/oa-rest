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
		{Id: 9, Code: "yinhanggongzuobu", Name: "银行工作部"},
	}
	_, err := db.Insert(&orgs)
	if err != nil {
		panic(err)
	}
}

func initUsers(db *xorm.Engine) {
	password := strings.ToUpper(common.EncodeMD5("123456"))
	users := []user.UsUser{
		{Id: 1, UserName: "zhangfugui", Password: password, Status: 1, RealName: "张夫贵", Phone: "0531-87905908"},
		{Id: 2, UserName: "zhenghao", Password: password, Status: 1, RealName: "郑浩", Phone: "0531-82615276"},
		{Id: 3, UserName: "xingyejiu", Password: password, Status: 1, RealName: "邢业久", Phone: "0531-87937086"},
		{Id: 4, UserName: "renhaijun", Password: password, Status: 1, RealName: "任海军", Phone: "0531-82615776"},
		{Id: 5, UserName: "dongxiaoyan", Password: password, Status: 1, RealName: "董晓燕", Phone: "0531-87066780"},
		{Id: 6, UserName: "sudan", Password: password, Status: 1, RealName: "苏丹", Phone: "0531-82616389"},
		{Id: 7, UserName: "liyezi", Password: password, Status: 1, RealName: "李叶子", Phone: "0531-87900319"},
		{Id: 8, UserName: "sunpengran", Password: password, Status: 1, RealName: "孙鹏然", Phone: "0531-87900318"},
		{Id: 9, UserName: "sunshilei", Password: password, Status: 1, RealName: "孙士磊", Phone: "0531-82612078"},
		{Id: 10, UserName: "zhanglanbin", Password: password, Status: 1, RealName: "张兰彬", Phone: "0531-87900317"},
		{Id: 11, UserName: "wangxiaodi", Password: password, Status: 1, RealName: "王晓迪", Phone: "0531-86922160"},
		{Id: 12, UserName: "xiangbin", Password: password, Status: 1, RealName: "相彬", Phone: "0531-82050822"},
		{Id: 13, UserName: "guobin", Password: password, Status: 1, RealName: "郭斌", Phone: "0531-87900315"},
		{Id: 14, UserName: "lishue", Password: password, Status: 1, RealName: "李书娥", Phone: "0531-87905920"},
		{Id: 15, UserName: "gaoyi", Password: password, Status: 1, RealName: "高毅", Phone: "0531-86922156"},
		{Id: 16, UserName: "xuxiaohui", Password: password, Status: 1, RealName: "徐晓辉", Phone: "0531-87930968"},
		{Id: 17, UserName: "xiejing", Password: password, Status: 1, RealName: "谢静", Phone: "0531-82612076"},
		{Id: 18, UserName: "wangqinghua", Password: password, Status: 1, RealName: "王庆华", Phone: "0531-87921356"},
		{Id: 19, UserName: "wangdong", Password: password, Status: 1, RealName: "王栋", Phone: "0531-87622158"},
		{Id: 20, UserName: "yuanqingxia", Password: password, Status: 1, RealName: "袁庆霞", Phone: "0531-87937616"},
		{Id: 21, UserName: "yuhongyuan", Password: password, Status: 1, RealName: "于红媛", Phone: "0531-87901617"},
		{Id: 22, UserName: "yuhaifang", Password: password, Status: 1, RealName: "于海芳", Phone: "0531-87900316"},
		{Id: 23, UserName: "zhurui", Password: password, Status: 1, RealName: "朱睿", Phone: "0531-88951027"},
		{Id: 24, UserName: "sijinrui", Password: password, Status: 1, RealName: "司津瑞", Phone: "0531-87900320"},
		{Id: 25, UserName: "miaohui", Password: password, Status: 1, RealName: "苗慧", Phone: "0531-88951160"},
		{Id: 26, UserName: "ludong", Password: password, Status: 1, RealName: "卢冬", Phone: "0531-88950905"},
		{Id: 51, UserName: "admin", Password: password, Status: 1, RealName: "超级管理员"},
		{Id: 52, UserName: "robot", Password: password, Status: 1, RealName: "智能机器人"},
	}
	_, err := db.Insert(&users)
	if err != nil {
		panic(err)
	}
}

func initRelations(db *xorm.Engine) {
	relations := []user.UsUserOrganization{
		{UserId: "zhangfugui", OrgId: 1},
		{UserId: "zhenghao", OrgId: 2},
		{UserId: "xingyejiu", OrgId: 3},
		{UserId: "renhaijun", OrgId: 3},
		{UserId: "dongxiaoyan", OrgId: 3},
		{UserId: "sudan", OrgId: 4},
		{UserId: "liyezi", OrgId: 4},
		{UserId: "sunpengran", OrgId: 4},
		//{UserId: "dongxiaoyan", OrgId: 4},
		{UserId: "sunshilei", OrgId: 5},
		{UserId: "zhanglanbin", OrgId: 5},
		{UserId: "wangxiaodi", OrgId: 5},
		{UserId: "xiangbin", OrgId: 6},
		{UserId: "guobin", OrgId: 6},
		{UserId: "lishue", OrgId: 6},
		{UserId: "gaoyi", OrgId: 6},
		{UserId: "xuxiaohui", OrgId: 7},
		{UserId: "xiejing", OrgId: 7},
		{UserId: "wangqinghua", OrgId: 7},
		{UserId: "wangdong", OrgId: 7},
		{UserId: "yuanqingxia", OrgId: 8},
		{UserId: "yuhongyuan", OrgId: 8},
		{UserId: "yuhaifang", OrgId: 8},
		{UserId: "zhurui", OrgId: 9},
		{UserId: "sijinrui", OrgId: 9},
		{UserId: "miaohui", OrgId: 9},
		{UserId: "ludong", OrgId: 9},
	}
	_, err := db.Insert(&relations)
	if err != nil {
		panic(err)
	}
}
