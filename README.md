## 济南市银行保险业协会OA项目后端服务

### 项目说明
- 后端技术栈：golang+gin+grpc
- 依赖服务
  - postgres（数据库）
  - minio（文件存储服务器）
  - ai-nova（大模型AI封装服务，通过grpc调用）
  - python fastapi服务（大模型AI封装服务，通过grpc调用）

> 本项目使用gin框架提供api服务，使用grpc+http（历史遗留）来调用AI服务

### 项目架构
- ai
  - grpc链接池及client封装
- cmd
  - 程序主入口
- common
  - 程序的通用代码模块
- config
  - env加载
- middleware
  - 程序中间件：日志、跨域、jwt鉴权、reqeustID等
- models
  - 业务功能模块，所有的接口都在此定义，可以结合钉钉的需求文档对照梳理
  - dashboard：控制台
  - docindex：单个文件qa索引
  - docqa：提供单页文档qa
  - document：公文相关的api
  - gendoc：公文生成相关的api
  - incoming：收文相关的api
  - lnk：快捷操作卡片相关的api
  - local：python大模型服务封装调用
  - meeting：会议相关的api
  - message：待办任务（通知类）相关的api
  - minio：文件存储服务相关的api
  - nova：golang版本的大模型封装服务
  - setting：超级管理员特殊角色、部门主任等相关的api
  - sharefile：文件共享相关的服务
  - summary：文档提取摘要相关的api
  - task：重点模块，无论是收文、发文、动态表单都基于此模块开发
  - user：用户/登陆/组织等相关的api
  - 
- utils
  - 工具类，目前生成word用
- ws
  - websocket模块，暂时没用到
- yaml
  - 部署相关的yaml配置文件，项目使用docker compose部署
- Dockerfile
  - docker 打包
- .env
  - 使用dotenv来管理配置项
  - .env.51是公司的测试环境（公司有台测试服务器：192.168.1.51）
  - .env.prod是客户现场的生产环境
  - .env.local是本地测试环境
  - .env.ali是阿里云服务器环境（目前已经不使用了）
- Makefile
  - 任务指令集

### 项目启动

```shell
make run
```
或者
```shell
go run ./cmd/oa-rest
```

### 公司测试环境部署方式
> 项目使用docker compose部署，yaml文件参照目录下的docker-compose.yaml
> 
公司内网测试服务部署在：192.168.1.51

执行：`make scp51` 会自动构建镜像，传输到51服务器，并自动更新服务

也配置了jenkins：192.168.1.51:8888，支持自动部署，账号密码参照钉钉文档资源清单

### 协会生产环境部署方式
协会网络是内外网隔离的，远程是无法调试的，请按照以下步骤进行服务更新
1. 去协会现场
2. 电脑通过网线连接内网（通过ping 192.168.0.201来验证是否通信正常）
3. 在项目根目录下执行：`make scp`，也会自动构建镜像，传输到生产服务器，并自动更新服务

如果需要手动更新，可以参照Makefile中的步骤，自己拆解完善

总的来说，部署就分三部
1. 打镜像
2. 将镜像传输到服务器，并load到docker里
3. 更新docker-compose.yaml中的镜像tag
4. 重新启动该服务


### 其他注意事项
1. 由于系统中使用了浏览器的麦克风录音功能，故系统并不通过ip访问（本地开发无所谓），而是通过域名（配置hosts）+自签名证书来实现安全访问
2. 通配域名：*.jinyinbaoxiehui.com。（目前只使用了oa.jinyinbaoxiehui.com和minio.jinyinbaoxiehui.com，指向的都是同一个内网ip地址，测试环境是192.168.1.51，生产环境是192.168.0.201）
3. 本地需要配置hosts
```shell
192.168.1.51 oa.jinyinbaoxiehui.com
192.168.1.51 minio.jinyinbaoxiehui.com
```
去了现场，hosts需要修改为：
```shell
192.168.0.201 oa.jinyinbaoxiehui.com
192.168.0.201 minio.jinyinbaoxiehui.com
```
4. 该证书可以问目前在现场兼职的同事要，在ssl目录下也放置了一份
5. 目前协会现场的所有台式机都已经安装了该证书，后续如果有新加的，按照以下步骤配置，即可正常访问oa（https://oa.jinyinbaoxiehui.com）
  1.安装ca证书
  2.配置hosts

### 其他2
- ai-nova项目是公开项目，由于未搭建私有的gitlab，放在gitee上，可以自行folk或者转到私有gitlab上继续完善
- 热线项目的结构与本项目一致，对照参考
- 