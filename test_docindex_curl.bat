@echo off
echo 正在测试文档索引上传接口...
echo.

REM 设置API地址
set API_URL=http://localhost:8080/api/docindex/upload

REM 如果有JWT token，请取消注释并设置
REM set AUTH_TOKEN=your_jwt_token_here

REM 测试文件
set TEST_FILE=test_man.docx

echo API地址: %API_URL%
echo 测试文件: %TEST_FILE%
echo.

REM 构建curl命令
if defined AUTH_TOKEN (
    echo 使用JWT认证
    curl -X POST %API_URL% ^
         -H "Authorization: Bearer %AUTH_TOKEN%" ^
         -F "file=@%TEST_FILE%" ^
         -v
) else (
    echo 不使用认证
    curl -X POST %API_URL% ^
         -F "file=@%TEST_FILE%" ^
         -v
)

echo.
echo 测试完成！
pause